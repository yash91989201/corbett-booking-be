package repository_test

import (
	"errors"
	"testing"
	"time"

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

	if err := runs.Transition("run-booking", model.BookingStatusBooking); !errors.Is(err, repository.ErrBookingInvalidStatus) {
		t.Fatalf("CREATED to BOOKING error = %v", err)
	}
	if err := runs.Transition("unassigned-booking", model.BookingStatusStarted); !errors.Is(err, repository.ErrBookingInvalidStatus) {
		t.Fatalf("unassigned STARTED error = %v", err)
	}
	if err := runs.Transition("run-booking", model.BookingStatusStarted); err != nil {
		t.Fatalf("CREATED to STARTED error = %v", err)
	}
	if err := runs.Transition("run-booking", model.BookingStatusStarted); err != nil {
		t.Fatalf("replayed STARTED error = %v", err)
	}
	if err := runs.Transition("run-booking", model.BookingStatusBooking); err != nil {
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
	if err := runs.Transition("run-booking", model.BookingStatusFailed); !errors.Is(err, repository.ErrBookingInvalidStatus) {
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
