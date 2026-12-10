package repository_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/testutil"
)

func testCopy(source *model.Booking, details *model.BookingDetails, passengers []model.BookingPassenger, id, sourceID string, agentID *string, at time.Time) (*model.Booking, *model.BookingDetails, []model.BookingPassenger) {
	booking := *source
	booking.ID = id
	booking.Name = "Test " + id
	booking.AgentID = agentID
	booking.Kind = model.BookingKindTest
	booking.SourceBookingID = &sourceID
	booking.Status = model.BookingStatusCreated
	booking.ConfigRevision = 1
	booking.ScheduledAt = at
	booking.CreatedAt = time.Now().UTC()
	booking.UpdatedAt = booking.CreatedAt
	detail := *details
	detail.BookingID = id
	detail.CheckIn = details.CheckIn.AddDate(0, 0, -2)
	detail.CheckOut = details.CheckIn.AddDate(0, 0, -1)
	copied := make([]model.BookingPassenger, len(passengers))
	for i, passenger := range passengers {
		copied[i] = passenger
		copied[i].ID = fmt.Sprintf("%s-p%d", id, i+1)
		copied[i].BookingID = id
	}
	return &booking, &detail, copied
}

func TestBookingRepositoryCreateTestCopiesAndEnforcesLimit(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, other := seedBookingAccounts(t, database)
	repo := repository.NewBookingRepository(database)
	scheduled := time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC)
	mustCreateBooking(t, repo, "test-source", &agent.ID, admin.ID, scheduled)
	source, sourceDetails, sourcePassengers, err := repo.Detail("test-source")
	if err != nil {
		t.Fatalf("Detail(source) error = %v", err)
	}

	// A copied configuration may reference a now-archived catalog selection.
	if _, err := database.Exec(`UPDATE booking_rooms SET archived_at = CURRENT_TIMESTAMP WHERE id = 'fixture-room'`); err != nil {
		t.Fatalf("archive fixture room: %v", err)
	}

	testAt := scheduled.Add(-2 * time.Hour)
	create := func(id string, agentID *string) error {
		booking, details, passengers := testCopy(source, sourceDetails, sourcePassengers, id, source.ID, agentID, testAt)
		return repo.CreateTest(source.ID, source.ConfigRevision, nil, booking, details, passengers, nil)
	}
	if err := create("test-1", &other.ID); err != nil {
		t.Fatalf("CreateTest() error = %v", err)
	}
	booking, details, passengers, err := repo.Detail("test-1")
	if err != nil {
		t.Fatalf("Detail(test) error = %v", err)
	}
	if booking.Kind != model.BookingKindTest || booking.SourceBookingID == nil || *booking.SourceBookingID != source.ID {
		t.Fatalf("copied booking = %#v", booking)
	}
	if booking.AgentID == nil || *booking.AgentID != other.ID {
		t.Fatalf("copied assignment = %#v", booking.AgentID)
	}
	if len(passengers) != len(sourcePassengers) || passengers[0].ID == sourcePassengers[0].ID ||
		passengers[0].BookingID != "test-1" {
		t.Fatalf("copied passengers = %#v", passengers)
	}
	if details.RoomID != sourceDetails.RoomID || !details.RoomArchived ||
		!details.CheckIn.Equal(sourceDetails.CheckIn.AddDate(0, 0, -2)) {
		t.Fatalf("copied details = %#v", details)
	}

	staleBooking, staleDetails, stalePassengers := testCopy(source, sourceDetails, sourcePassengers, "stale", source.ID, &agent.ID, testAt)
	if err := repo.CreateTest(source.ID, 2, nil, staleBooking, staleDetails, stalePassengers, nil); !errors.Is(err, repository.ErrBookingRevisionStale) {
		t.Fatalf("stale CreateTest error = %v", err)
	}
	if err := create("test-2", &agent.ID); err != nil {
		t.Fatalf("CreateTest(test-2) error = %v", err)
	}

	// Two requests race for the last slot; exactly one wins.
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, id := range []string{"test-3", "test-4"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			results <- create(id, &agent.ID)
		}(id)
	}
	wg.Wait()
	close(results)
	succeeded, limited := 0, 0
	for err := range results {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, repository.ErrBookingTestLimit):
			limited++
		default:
			t.Fatalf("concurrent CreateTest error = %v", err)
		}
	}
	if succeeded != 1 || limited != 1 {
		t.Fatalf("concurrent results: succeeded=%d limited=%d", succeeded, limited)
	}

	// Deleting a test does not refund its lifetime slot.
	if err := repo.Delete("test-1"); err != nil {
		t.Fatalf("Delete(test-1) error = %v", err)
	}
	var slotCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM booking_test_slots WHERE source_booking_id = $1`, source.ID).Scan(&slotCount); err != nil {
		t.Fatalf("count slots: %v", err)
	}
	if slotCount != 3 {
		t.Fatalf("slots after test delete = %d, want 3", slotCount)
	}
	if err := create("test-5", &agent.ID); !errors.Is(err, repository.ErrBookingTestLimit) {
		t.Fatalf("fourth CreateTest error = %v", err)
	}

	// A source with any test record cannot be deleted.
	if err := repo.Delete(source.ID); !errors.Is(err, repository.ErrBookingHasTests) {
		t.Fatalf("Delete(source) error = %v", err)
	}
	nestedBooking, nestedDetails, nestedPassengers := testCopy(source, sourceDetails, sourcePassengers, "nested", "test-2", &agent.ID, testAt)
	if err := repo.CreateTest("test-2", 1, nil, nestedBooking, nestedDetails, nestedPassengers, nil); !errors.Is(err, repository.ErrBookingInvalidTestSource) {
		t.Fatalf("test as source error = %v", err)
	}
	for _, id := range []string{"test-2", "test-3", "test-4"} {
		if err := repo.Delete(id); err != nil && !errors.Is(err, repository.ErrBookingNotFound) {
			t.Fatalf("Delete(%s) error = %v", id, err)
		}
	}
	if err := repo.Delete(source.ID); err != nil {
		t.Fatalf("Delete(source after tests) error = %v", err)
	}
}
