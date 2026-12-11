package repository_test

import (
	"errors"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/testutil"
)

func TestBookingRunTransitionsAndAtomicResult(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, _ := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	runs := repository.NewBookingRunRepository(database)
	scheduled := time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC)
	mustCreateBooking(t, bookings, "run-booking", &agent.ID, admin.ID, scheduled)
	mustCreateBooking(t, bookings, "unassigned-booking", nil, admin.ID, scheduled)
	mustCreateBooking(t, bookings, "ready-booking", &agent.ID, admin.ID, scheduled)
	if _, err := database.Exec(`UPDATE bookings SET status = 'READY' WHERE id = 'ready-booking'`); err != nil {
		t.Fatalf("seed READY booking: %v", err)
	}
	if err := runs.Transition("ready-booking", model.BookingStatusBooking, true); !errors.Is(err, repository.ErrBookingInvalidStatus) {
		t.Fatalf("READY to BOOKING error = %v", err)
	}
	// Existing internal producers may still start a ready booking.
	if err := runs.Transition("ready-booking", model.BookingStatusStarted, true); err != nil {
		t.Fatalf("READY to STARTED error = %v", err)
	}

	if err := runs.Transition("run-booking", model.BookingStatusBooking, true); !errors.Is(err, repository.ErrBookingInvalidStatus) {
		t.Fatalf("CREATED to BOOKING error = %v", err)
	}
	if err := runs.Transition("unassigned-booking", model.BookingStatusStarted, true); !errors.Is(err, repository.ErrBookingInvalidStatus) {
		t.Fatalf("unassigned STARTED error = %v", err)
	}
	if err := runs.Transition("run-booking", model.BookingStatusStarted, true); err != nil {
		t.Fatalf("CREATED to STARTED error = %v", err)
	}
	if err := runs.Transition("run-booking", model.BookingStatusStarted, true); err != nil {
		t.Fatalf("replayed STARTED error = %v", err)
	}
	if err := runs.Transition("run-booking", model.BookingStatusBooking, true); err != nil {
		t.Fatalf("STARTED to BOOKING error = %v", err)
	}

	result := model.BookingResult{
		RedirectURL:  "https://provider.example/booking/1",
		PermitPDFURL: "https://provider.example/permit/1.pdf",
		AmountPaise:  125000,
	}
	negative := result
	negative.AmountPaise = -1
	if err := runs.Complete("run-booking", negative); err == nil {
		t.Fatal("negative amount completed")
	}
	if booking, _, _, err := bookings.Detail("run-booking"); err != nil || booking.Status != model.BookingStatusBooking || booking.Result != nil {
		t.Fatalf("booking after failed result = %#v, err = %v", booking, err)
	}

	// The assignee may be deleted after the run started; completion still
	// follows the normal rules.
	if _, err := database.Exec(`DELETE FROM users WHERE id = $1`, agent.ID); err != nil {
		t.Fatalf("delete agent: %v", err)
	}
	if err := runs.Complete("run-booking", result); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if err := runs.Complete("run-booking", result); err != nil {
		t.Fatalf("replayed Complete() error = %v", err)
	}
	conflicting := result
	conflicting.AmountPaise++
	if err := runs.Complete("run-booking", conflicting); !errors.Is(err, repository.ErrBookingRunConflict) {
		t.Fatalf("conflicting Complete() error = %v, want ErrBookingRunConflict", err)
	}
	if err := runs.Transition("run-booking", model.BookingStatusFailed, true); !errors.Is(err, repository.ErrBookingInvalidStatus) {
		t.Fatalf("PERMIT to FAILED error = %v", err)
	}

	booking, _, _, err := bookings.Detail("run-booking")
	if err != nil {
		t.Fatalf("Detail() error = %v", err)
	}
	if booking.Status != model.BookingStatusPermit || booking.Result == nil {
		t.Fatalf("booking = %#v", booking)
	}
	if booking.Result.RedirectURL != result.RedirectURL ||
		booking.Result.PermitPDFURL != result.PermitPDFURL ||
		booking.Result.AmountPaise != result.AmountPaise ||
		booking.Result.CreatedAt.IsZero() {
		t.Fatalf("result = %#v", booking.Result)
	}
}

func TestBookingRunLogIdempotencyAndPagination(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, _ := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	runs := repository.NewBookingRunRepository(database)
	scheduled := time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC)
	mustCreateBooking(t, bookings, "log-booking", &agent.ID, admin.ID, scheduled)

	first := &model.BookingRunLog{
		BookingID: "log-booking", EventID: "event-1", Phase: "open", Step: "open-site",
		Outcome: "opened", DurationMS: 120,
	}
	created, err := runs.AppendLog(first)
	if err != nil || !created {
		t.Fatalf("AppendLog() created = %t, err = %v", created, err)
	}
	replay := *first
	created, err = runs.AppendLog(&replay)
	if err != nil || created {
		t.Fatalf("replayed AppendLog() created = %t, err = %v", created, err)
	}
	conflicting := *first
	conflicting.Outcome = "different"
	if _, err := runs.AppendLog(&conflicting); !errors.Is(err, repository.ErrBookingRunConflict) {
		t.Fatalf("conflicting AppendLog() error = %v", err)
	}
	for i, event := range []string{"event-2", "event-3"} {
		log := &model.BookingRunLog{
			BookingID: "log-booking", EventID: event, Phase: "book", Step: "step-" + event,
			Outcome: "done", DurationMS: int64(i + 1),
		}
		if created, err := runs.AppendLog(log); err != nil || !created {
			t.Fatalf("AppendLog(%s) created = %t, err = %v", event, created, err)
		}
	}

	logs, more, err := runs.ListLogs("log-booking", 0, 2)
	if err != nil || !more || len(logs) != 2 {
		t.Fatalf("ListLogs() = %#v, more = %t, err = %v", logs, more, err)
	}
	if logs[0].EventID != "event-1" || logs[1].EventID != "event-2" {
		t.Fatalf("log order = %#v", logs)
	}
	logs, more, err = runs.ListLogs("log-booking", logs[1].ID, 2)
	if err != nil || more || len(logs) != 1 || logs[0].EventID != "event-3" {
		t.Fatalf("page 2 = %#v, more = %t, err = %v", logs, more, err)
	}

	missing := &model.BookingRunLog{BookingID: "missing-booking", EventID: "event-1", Phase: "p", Step: "s", Outcome: "o"}
	if _, err := runs.AppendLog(missing); !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("AppendLog(missing) error = %v", err)
	}
}

func insertTestRunBooking(t *testing.T, database *sqlx.DB, id, sourceID, agentID string) {
	t.Helper()
	if _, err := database.Exec(`INSERT INTO bookings (
			id, name, agent_id, created_by_admin_id, status, kind, source_booking_id, scheduled_at
		) VALUES ($1, $2, $3, 'booking-admin', 'CREATED', 'TEST', $4, '2030-01-02T10:00:00Z')`,
		id, "Test "+id, agentID, sourceID); err != nil {
		t.Fatalf("insert test booking: %v", err)
	}
}

func TestBookingTestRunLifecycleAndIsolation(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, _ := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	runs := repository.NewBookingRunRepository(database)
	scheduled := time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC)
	mustCreateBooking(t, bookings, "real-source", &agent.ID, admin.ID, scheduled)
	insertTestRunBooking(t, database, "test-run", "real-source", agent.ID)

	// A real booking keeps the normal path even when test runs are gated.
	if err := runs.Transition("real-source", model.BookingStatusStarted, false); err != nil {
		t.Fatalf("real Transition() error = %v", err)
	}
	// Without a dry-run consumer, a test stays out of executable work.
	if err := runs.Transition("test-run", model.BookingStatusStarted, false); !errors.Is(err, repository.ErrBookingTestRun) {
		t.Fatalf("gated test Transition() error = %v", err)
	}
	if err := runs.Transition("test-run", model.BookingStatusStarted, true); err != nil {
		t.Fatalf("test Transition(STARTED) error = %v", err)
	}
	if err := runs.Transition("test-run", model.BookingStatusBooking, true); err != nil {
		t.Fatalf("test Transition(BOOKING) error = %v", err)
	}

	// The real completion path rejects a test without writing a result.
	if err := runs.Complete("test-run", model.BookingResult{
		RedirectURL: "https://provider.example/1", PermitPDFURL: "https://provider.example/1.pdf",
	}); !errors.Is(err, repository.ErrBookingTestRun) {
		t.Fatalf("Complete(test) error = %v", err)
	}
	if err := runs.CompleteTest("test-run"); err != nil {
		t.Fatalf("CompleteTest() error = %v", err)
	}
	if err := runs.CompleteTest("test-run"); err != nil {
		t.Fatalf("replayed CompleteTest() error = %v", err)
	}
	if err := runs.CompleteTest("real-source"); !errors.Is(err, repository.ErrBookingTestRun) {
		t.Fatalf("CompleteTest(real) error = %v", err)
	}
	var status model.BookingStatus
	if err := database.QueryRow(`SELECT status FROM bookings WHERE id = 'test-run'`).Scan(&status); err != nil {
		t.Fatalf("read test status: %v", err)
	}
	var results int
	if err := database.QueryRow(`SELECT COUNT(*) FROM booking_results WHERE booking_id = 'test-run'`).Scan(&results); err != nil {
		t.Fatalf("count test results: %v", err)
	}
	if status != model.BookingStatusTestCompleted || results != 0 {
		t.Fatalf("test status = %s, results = %d", status, results)
	}

	// Logs follow the booking they were written for.
	if _, err := runs.AppendLog(&model.BookingRunLog{
		BookingID: "test-run", EventID: "test-1", Phase: "open", Step: "open-site",
		Outcome: "opened", DurationMS: 10,
	}); err != nil {
		t.Fatalf("AppendLog(test) error = %v", err)
	}
	testLogs, _, err := runs.ListLogs("test-run", 0, 10)
	if err != nil || len(testLogs) != 1 {
		t.Fatalf("test logs = %#v, %v", testLogs, err)
	}
	sourceLogs, _, err := runs.ListLogs("real-source", 0, 10)
	if err != nil || len(sourceLogs) != 0 {
		t.Fatalf("source logs = %#v, %v", sourceLogs, err)
	}
}
