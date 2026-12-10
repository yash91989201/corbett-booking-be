package repository_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/testutil"
)

func seedBookingAccounts(t *testing.T, database *sqlx.DB) (*model.User, *model.User, *model.User) {
	t.Helper()
	admin := testutil.SeedUser(t, database, testutil.UserOptions{
		ID: "booking-admin", Email: "booking-admin@example.com", Role: model.RoleAdmin,
	}).User
	agent := testutil.SeedUser(t, database, testutil.UserOptions{
		ID: "booking-agent", Email: "booking-agent@example.com", Role: model.RoleAgent,
	}).User
	other := testutil.SeedUser(t, database, testutil.UserOptions{
		ID: "booking-other", Email: "booking-other@example.com", Role: model.RoleAgent,
	}).User
	return admin, agent, other
}

func newBooking(id string, agentID *string, adminID string, scheduledAt time.Time) (*model.Booking, *model.BookingDetails, []model.BookingPassenger) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	payment := string(model.PaymentTypeUPI)
	settings := model.BookingSettings{PaymentType: &payment}
	bookingType := model.BookingTypeIndian
	booking := &model.Booking{
		ID:               id,
		Name:             "Booking " + id,
		AgentID:          agentID,
		CreatedByAdminID: adminID,
		Status:           model.BookingStatusCreated,
		BookingType:      &bookingType,
		ScheduledAt:      scheduledAt,
		Settings:         settings,
		ConfigRevision:   1,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	details := &model.BookingDetails{
		BookingID: id,
		CheckIn:   time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC),
		CheckOut:  time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC),
		RoomCount: 2,
		RoomID:    "fixture-room",
		StayID:    "fixture-stay",
	}
	passengers := []model.BookingPassenger{
		{
			ID: id + "-p1", BookingID: id, Position: 1, Name: "Asha", Gender: model.GenderFemale,
			Age: 30, PaxCategory: model.PaxCategoryIndian, TouristType: model.TouristTypeIndiaSAARCOCI,
			Nationality: "India", IDType: model.IDTypeAadhaar,
		},
		{
			ID: id + "-p2", BookingID: id, Position: 2, Name: "Ravi", Gender: model.GenderMale,
			Age: 34, PaxCategory: model.PaxCategoryIndian, TouristType: model.TouristTypeIndiaSAARCOCI,
			Nationality: "India", IDType: model.IDTypePassport,
		},
	}
	return booking, details, passengers
}

func mustCreateBooking(t *testing.T, repo repository.BookingRepository, id string, agentID *string, adminID string, scheduledAt time.Time) {
	t.Helper()
	booking, details, passengers := newBooking(id, agentID, adminID, scheduledAt)
	if err := repo.Create(booking, details, passengers, nil); err != nil {
		t.Fatalf("Create(%s) error = %v", id, err)
	}
}

func TestBookingRepositoryCreateAndDetail(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, _ := seedBookingAccounts(t, database)
	repo := repository.NewBookingRepository(database)
	scheduled := time.Date(2026, 12, 10, 4, 30, 0, 123000000, time.UTC)
	mustCreateBooking(t, repo, "detail-booking", &agent.ID, admin.ID, scheduled)

	booking, details, passengers, err := repo.Detail("detail-booking")
	if err != nil {
		t.Fatalf("Detail() error = %v", err)
	}
	if booking.CreatedByAdminID != admin.ID || booking.AgentID == nil || *booking.AgentID != agent.ID {
		t.Fatalf("booking = %#v", booking)
	}
	if !booking.ScheduledAt.Equal(scheduled) || booking.Status != model.BookingStatusCreated || booking.ConfigRevision != 1 {
		t.Fatalf("booking timing/status = %#v", booking)
	}
	if booking.BookingType == nil || *booking.BookingType != model.BookingTypeIndian {
		t.Fatalf("booking type = %#v, want indian", booking.BookingType)
	}
	if booking.Settings.PaymentType == nil || *booking.Settings.PaymentType != string(model.PaymentTypeUPI) {
		t.Fatalf("settings = %#v", booking.Settings)
	}
	if booking.Settings.OTPPath != model.OTPPathFresh {
		t.Fatalf("legacy otp_path = %q, want fresh", booking.Settings.OTPPath)
	}
	if details.RoomCount != 2 || !details.CheckOut.After(details.CheckIn) {
		t.Fatalf("details = %#v", details)
	}
	if len(passengers) != 2 || passengers[0].Position != 1 || passengers[0].IDValueEncrypted != nil {
		t.Fatalf("passengers = %#v", passengers)
	}

	if _, _, _, err := repo.Detail("missing-booking"); !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("Detail(missing) error = %v, want ErrBookingNotFound", err)
	}

	page, more, err := repo.List(nil, nil, 25)
	if err != nil || more || len(page) != 1 || page[0].ID != "detail-booking" || page[0].ConfigRevision != 1 {
		t.Fatalf("admin List() = %#v, more=%t, err=%v", page, more, err)
	}
	if len(page) != 1 || page[0].BookingType == nil || *page[0].BookingType != model.BookingTypeIndian {
		t.Fatalf("list booking type = %#v, want indian", page[0].BookingType)
	}
	agentPage, _, err := repo.List(&agent.ID, nil, 25)
	if err != nil || len(agentPage) != 1 {
		t.Fatalf("agent List() = %#v, err=%v", agentPage, err)
	}
	otherPage, _, err := repo.List(nil, nil, 25)
	if err != nil || len(otherPage) != 1 {
		t.Fatalf("List(nil) = %#v, err=%v", otherPage, err)
	}
	otherAgent := "booking-other"
	empty, _, err := repo.List(&otherAgent, nil, 25)
	if err != nil || len(empty) != 0 {
		t.Fatalf("unassigned agent List() = %#v, err=%v", empty, err)
	}
}

func TestBookingRepositoryListCursor(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, _ := seedBookingAccounts(t, database)
	repo := repository.NewBookingRepository(database)
	base := time.Date(2026, 12, 10, 4, 30, 0, 0, time.UTC)
	for index, id := range []string{"page-a", "page-b", "page-c"} {
		mustCreateBooking(t, repo, id, &agent.ID, admin.ID, base.Add(time.Duration(index)*time.Hour))
	}

	first, more, err := repo.List(nil, nil, 2)
	if err != nil || !more || len(first) != 2 || first[0].ID != "page-a" || first[1].ID != "page-b" {
		t.Fatalf("first page = %#v, more=%t, err=%v", first, more, err)
	}
	second, more, err := repo.List(nil, &repository.BookingCursor{ScheduledAt: first[1].ScheduledAt, ID: first[1].ID}, 2)
	if err != nil || more || len(second) != 1 || second[0].ID != "page-c" {
		t.Fatalf("second page = %#v, more=%t, err=%v", second, more, err)
	}
}

func TestBookingRepositoryUpdatePreservesIdentityAndRevision(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, other := seedBookingAccounts(t, database)
	repo := repository.NewBookingRepository(database)
	scheduled := time.Date(2026, 12, 10, 4, 30, 0, 0, time.UTC)
	mustCreateBooking(t, repo, "update-booking", &agent.ID, admin.ID, scheduled)

	encrypted, keyID := "ciphertext", "key-v1"
	passengers := []model.BookingPassenger{
		{
			ID: "update-booking-p1", BookingID: "update-booking", Position: 1, Name: "Asha",
			Gender: model.GenderFemale, Age: 30, PaxCategory: model.PaxCategoryIndian,
			TouristType: model.TouristTypeIndiaSAARCOCI, Nationality: "India",
			IDType: model.IDTypePassport, IDValueEncrypted: &encrypted, IDValueKeyID: &keyID,
		},
	}
	name := "Renamed"
	newScheduled := scheduled.Add(2 * time.Hour)
	zoom := 1.4
	settings := model.BookingSettings{QRZoom: &zoom}
	details := &model.BookingDetails{
		BookingID: "update-booking",
		CheckIn:   time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC),
		CheckOut:  time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC),
		RoomCount: 3, RoomID: "fixture-room", StayID: "fixture-stay",
	}
	foreigner := model.BookingTypeForeigner
	booking, gotDetails, gotPassengers, err := repo.Update("update-booking", repository.BookingPatch{
		ExpectedRevision: 1, Name: &name, BookingType: &foreigner, ScheduledAt: &newScheduled, Settings: &settings,
		Details: details, Passengers: &passengers,
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if booking.Name != name || booking.ConfigRevision != 2 || !booking.ScheduledAt.Equal(newScheduled) {
		t.Fatalf("booking = %#v", booking)
	}
	if booking.BookingType == nil || *booking.BookingType != model.BookingTypeForeigner {
		t.Fatalf("updated booking type = %#v, want foreigner", booking.BookingType)
	}
	if gotDetails.RoomCount != 3 || gotDetails.StayName != "Fixture Stay" {
		t.Fatalf("details = %#v", gotDetails)
	}
	if len(gotPassengers) != 1 || gotPassengers[0].IDValueEncrypted == nil || *gotPassengers[0].IDValueEncrypted != encrypted {
		t.Fatalf("passengers = %#v", gotPassengers)
	}

	_, _, _, err = repo.Update("update-booking", repository.BookingPatch{ExpectedRevision: 1, Name: &name})
	if !errors.Is(err, repository.ErrBookingRevisionStale) {
		t.Fatalf("stale Update() error = %v, want ErrBookingRevisionStale", err)
	}
	unchanged, _, _, err := repo.Detail("update-booking")
	if err != nil || unchanged.ConfigRevision != 2 || unchanged.Name != name {
		t.Fatalf("booking after stale update = %#v, %v", unchanged, err)
	}

	if err := repo.SetFeedback("update-booking", agent.ID, new("great trip")); err != nil {
		t.Fatalf("SetFeedback() error = %v", err)
	}
	withFeedback, _, _, err := repo.Detail("update-booking")
	if err != nil || withFeedback.AgentFeedback == nil || *withFeedback.AgentFeedback != "great trip" || withFeedback.ConfigRevision != 2 {
		t.Fatalf("booking with feedback = %#v, %v", withFeedback, err)
	}

	reassigned, _, _, err := repo.Update("update-booking", repository.BookingPatch{ExpectedRevision: 2, AgentID: &other.ID})
	if err != nil {
		t.Fatalf("reassign error = %v", err)
	}
	if reassigned.AgentID == nil || *reassigned.AgentID != other.ID || reassigned.AgentFeedback != nil || reassigned.ConfigRevision != 3 {
		t.Fatalf("reassigned = %#v", reassigned)
	}
	if reassigned.BookingType == nil || *reassigned.BookingType != model.BookingTypeForeigner {
		t.Fatalf("booking type after nil patch = %#v, want preserved foreigner", reassigned.BookingType)
	}
	if err := repo.SetFeedback("update-booking", agent.ID, new("late feedback")); !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("former agent feedback error = %v, want ErrBookingNotFound", err)
	}
	if err := repo.SetFeedback("update-booking", other.ID, nil); err != nil {
		t.Fatalf("clear feedback error = %v", err)
	}
}

func TestBookingRepositoryUpdateRollsBackOnFailure(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, _ := seedBookingAccounts(t, database)
	repo := repository.NewBookingRepository(database)
	mustCreateBooking(t, repo, "rollback-booking", &agent.ID, admin.ID, time.Now().UTC())

	name := "Should Not Persist"
	duplicate := []model.BookingPassenger{
		{
			ID: "rollback-p1", BookingID: "rollback-booking", Position: 1, Name: "A",
			Gender: model.GenderMale, Age: 30, PaxCategory: model.PaxCategoryIndian,
			TouristType: model.TouristTypeIndiaSAARCOCI, Nationality: "India", IDType: model.IDTypePassport,
		},
		{
			ID: "rollback-p2", BookingID: "rollback-booking", Position: 1, Name: "B",
			Gender: model.GenderMale, Age: 30, PaxCategory: model.PaxCategoryIndian,
			TouristType: model.TouristTypeIndiaSAARCOCI, Nationality: "India", IDType: model.IDTypePassport,
		},
	}
	if _, _, _, err := repo.Update("rollback-booking", repository.BookingPatch{
		ExpectedRevision: 1, Name: &name, Passengers: &duplicate,
	}); err == nil {
		t.Fatal("Update() with duplicate positions succeeded")
	}
	booking, _, passengers, err := repo.Detail("rollback-booking")
	if err != nil {
		t.Fatalf("Detail() error = %v", err)
	}
	if booking.Name == name || booking.ConfigRevision != 1 || len(passengers) != 2 {
		t.Fatalf("booking after rollback = %#v, passengers=%d", booking, len(passengers))
	}
}

func TestBookingRepositoryDeleteOnlyCreated(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, _ := seedBookingAccounts(t, database)
	repo := repository.NewBookingRepository(database)
	mustCreateBooking(t, repo, "delete-booking", &agent.ID, admin.ID, time.Now().UTC())

	if _, err := database.Exec(`UPDATE bookings SET status = 'STARTED' WHERE id = 'delete-booking'`); err != nil {
		t.Fatalf("set started: %v", err)
	}
	if err := repo.Delete("delete-booking"); !errors.Is(err, repository.ErrBookingNotEditable) {
		t.Fatalf("Delete(started) error = %v, want ErrBookingNotEditable", err)
	}
	if _, err := database.Exec(`UPDATE bookings SET status = 'CREATED' WHERE id = 'delete-booking'`); err != nil {
		t.Fatalf("set created: %v", err)
	}
	if err := repo.Delete("delete-booking"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, _, _, err := repo.Detail("delete-booking"); !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("Detail(deleted) error = %v, want ErrBookingNotFound", err)
	}
	var counts int
	if err := database.Get(&counts, `SELECT COUNT(*) FROM booking_passengers WHERE booking_id = 'delete-booking'`); err != nil || counts != 0 {
		t.Fatalf("passengers after delete = %d, %v", counts, err)
	}
	if err := repo.Delete("delete-booking"); !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("second Delete() error = %v, want ErrBookingNotFound", err)
	}
}

func TestBookingRepositoryConcurrentUpdateOneWins(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, _ := seedBookingAccounts(t, database)
	repo := repository.NewBookingRepository(database)
	mustCreateBooking(t, repo, "race-booking", &agent.ID, admin.ID, time.Now().UTC())

	names := []string{"First", "Second"}
	results := make([]error, len(names))
	var start sync.WaitGroup
	start.Add(1)
	var done sync.WaitGroup
	done.Add(len(names))
	for index := range names {
		go func(index int) {
			defer done.Done()
			start.Wait()
			name := names[index]
			_, _, _, err := repo.Update("race-booking", repository.BookingPatch{
				ExpectedRevision: 1, Name: &name,
			})
			results[index] = err
		}(index)
	}
	start.Done()
	done.Wait()

	successes, stale := 0, 0
	for _, err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, repository.ErrBookingRevisionStale):
			stale++
		default:
			t.Fatalf("unexpected update error = %v", err)
		}
	}
	if successes != 1 || stale != 1 {
		t.Fatalf("successes=%d stale=%d, want 1 and 1", successes, stale)
	}
	booking, _, _, err := repo.Detail("race-booking")
	if err != nil || booking.ConfigRevision != 2 {
		t.Fatalf("booking after race = %#v, %v", booking, err)
	}
}

func TestBookingRepositoryReassignmentLosesConcurrentAgentDeletion(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, other := seedBookingAccounts(t, database)
	repo := repository.NewBookingRepository(database)
	mustCreateBooking(t, repo, "concurrent-booking", &agent.ID, admin.ID, time.Now().UTC())

	tx, err := database.Beginx()
	if err != nil {
		t.Fatalf("begin delete transaction: %v", err)
	}
	if _, err := tx.Exec(`SELECT id FROM users WHERE id = $1 FOR UPDATE`, other.ID); err != nil {
		_ = tx.Rollback()
		t.Fatalf("lock target agent: %v", err)
	}

	updateDone := make(chan error, 1)
	go func() {
		_, _, _, updateErr := repo.Update("concurrent-booking", repository.BookingPatch{
			ExpectedRevision: 1, AgentID: &other.ID,
		})
		updateDone <- updateErr
	}()

	waitForBlockedQuery(t, database, "%FOR SHARE%")
	if _, err := tx.Exec(`DELETE FROM users WHERE id = $1`, other.ID); err != nil {
		_ = tx.Rollback()
		t.Fatalf("delete target agent: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit delete: %v", err)
	}

	if err := <-updateDone; !errors.Is(err, repository.ErrBookingAgentNotFound) {
		t.Fatalf("Update() error = %v, want ErrBookingAgentNotFound", err)
	}
	booking, _, _, err := repo.Detail("concurrent-booking")
	if err != nil || booking.ConfigRevision != 1 || booking.AgentID == nil || *booking.AgentID != agent.ID {
		t.Fatalf("booking after concurrent delete = %#v, %v", booking, err)
	}
}

func TestBookingRepositoryFeedbackSerializesWithReassignment(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, other := seedBookingAccounts(t, database)
	repo := repository.NewBookingRepository(database)
	mustCreateBooking(t, repo, "feedback-race", &agent.ID, admin.ID, time.Now().UTC())

	tx, err := database.Beginx()
	if err != nil {
		t.Fatalf("begin reassignment transaction: %v", err)
	}
	if _, err := tx.Exec(`SELECT id FROM bookings WHERE id = $1 FOR UPDATE`, "feedback-race"); err != nil {
		_ = tx.Rollback()
		t.Fatalf("lock booking: %v", err)
	}
	feedbackDone := make(chan error, 1)
	go func() {
		feedbackDone <- repo.SetFeedback("feedback-race", agent.ID, new("from former agent"))
	}()
	waitForBlockedQuery(t, database, "%FOR UPDATE%")
	if _, err := tx.Exec(`UPDATE bookings SET agent_id = $2 WHERE id = $1`, "feedback-race", other.ID); err != nil {
		_ = tx.Rollback()
		t.Fatalf("reassign booking: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit reassignment: %v", err)
	}
	if err := <-feedbackDone; !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("SetFeedback() error = %v, want ErrBookingNotFound", err)
	}
	booking, _, _, err := repo.Detail("feedback-race")
	if err != nil || booking.AgentFeedback != nil || booking.AgentID == nil || *booking.AgentID != other.ID {
		t.Fatalf("booking after feedback race = %#v, %v", booking, err)
	}
}

func waitForBlockedQuery(t *testing.T, database *sqlx.DB, pattern string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var waiting int
		err := database.Get(&waiting, `SELECT COUNT(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'
			AND query LIKE $1`, pattern)
		if err != nil {
			t.Fatalf("inspect waiting locks: %v", err)
		}
		if waiting > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("booking update did not block on the booking row lock")
}

func TestBookingRepositoryWhatsAppFallbackAndOverrides(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin := testutil.SeedUser(t, database, testutil.UserOptions{
		ID: "whatsapp-admin", Email: "whatsapp-admin@example.com", Role: model.RoleAdmin,
	}).User
	agentNumber, otherNumber := "+919000000001", "+919000000002"
	agent := testutil.SeedUser(t, database, testutil.UserOptions{
		ID: "whatsapp-agent", Email: "whatsapp-agent@example.com", Role: model.RoleAgent, WhatsAppNumber: agentNumber,
	}).User
	other := testutil.SeedUser(t, database, testutil.UserOptions{
		ID: "whatsapp-other", Email: "whatsapp-other@example.com", Role: model.RoleAgent, WhatsAppNumber: otherNumber,
	}).User
	repo := repository.NewBookingRepository(database)
	booking, details, passengers := newBooking("whatsapp-booking", &agent.ID, admin.ID, time.Date(2026, 12, 10, 4, 30, 0, 0, time.UTC))
	if err := repo.Create(booking, details, passengers, nil); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if booking.AgentWhatsAppNumber == nil || *booking.AgentWhatsAppNumber != agentNumber {
		t.Fatalf("Create() fallback = %v", booking.AgentWhatsAppNumber)
	}
	got, _, _, err := repo.Detail(booking.ID)
	if err != nil || got.AgentWhatsAppNumber == nil || *got.AgentWhatsAppNumber != agentNumber {
		t.Fatalf("Detail() fallback = %#v, %v", got, err)
	}

	override := "+918000000001"
	settings := model.BookingSettings{WhatsAppNumber: &override}
	updated, _, _, err := repo.Update(booking.ID, repository.BookingPatch{ExpectedRevision: 1, Settings: &settings})
	if err != nil {
		t.Fatalf("override Update() error = %v", err)
	}
	if updated.Settings.WhatsAppNumber == nil || *updated.Settings.WhatsAppNumber != override ||
		updated.AgentWhatsAppNumber == nil || *updated.AgentWhatsAppNumber != agentNumber {
		t.Fatalf("override result = %#v", updated)
	}
	got, _, _, err = repo.Detail(booking.ID)
	if err != nil || got.Settings.WhatsAppNumber == nil || *got.Settings.WhatsAppNumber != override {
		t.Fatalf("persisted override = %#v, %v", got, err)
	}

	updated, _, _, err = repo.Update(booking.ID, repository.BookingPatch{ExpectedRevision: 2, AgentID: &other.ID})
	if err != nil {
		t.Fatalf("reassignment error = %v", err)
	}
	if updated.AgentID == nil || *updated.AgentID != other.ID ||
		updated.AgentWhatsAppNumber == nil || *updated.AgentWhatsAppNumber != otherNumber {
		t.Fatalf("reassigned fallback = %#v", updated)
	}

	if _, err := database.Exec(`DELETE FROM users WHERE id = $1`, other.ID); err != nil {
		t.Fatalf("delete assigned agent: %v", err)
	}
	got, _, _, err = repo.Detail(booking.ID)
	if err != nil || got.AgentID != nil || got.AgentWhatsAppNumber != nil {
		t.Fatalf("Detail() after agent deletion = %#v, %v", got, err)
	}
	if got.Settings.WhatsAppNumber == nil || *got.Settings.WhatsAppNumber != override {
		t.Fatalf("override after agent deletion = %#v", got.Settings)
	}
}

func TestBookingRepositoryLegacyBookingTypeIsNull(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, _ := seedBookingAccounts(t, database)
	repo := repository.NewBookingRepository(database)
	booking, details, passengers := newBooking("legacy-type-booking", &agent.ID, admin.ID, time.Now().UTC())
	booking.BookingType = nil
	if err := repo.Create(booking, details, passengers, nil); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	got, _, _, err := repo.Detail("legacy-type-booking")
	if err != nil {
		t.Fatalf("Detail() error = %v", err)
	}
	if got.BookingType != nil {
		t.Fatalf("legacy booking type = %#v, want nil", got.BookingType)
	}
	page, _, err := repo.List(nil, nil, 25)
	if err != nil || len(page) != 1 || page[0].BookingType != nil {
		t.Fatalf("legacy List() = %#v, err=%v, want nil booking type", page, err)
	}
	name := "Renamed legacy"
	updated, _, _, err := repo.Update("legacy-type-booking", repository.BookingPatch{ExpectedRevision: 1, Name: &name})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.BookingType != nil || updated.ConfigRevision != 2 {
		t.Fatalf("legacy after nil patch = %#v, want nil type at revision 2", updated)
	}
}
