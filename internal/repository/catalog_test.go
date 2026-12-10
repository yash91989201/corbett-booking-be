package repository_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/testutil"
)

// An archive that holds the room row lock must finish before a new selection
// can read it, so the selection sees the archived state.
func TestArchiveRoomSerializesWithNewSelection(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, _ := seedBookingAccounts(t, database)
	repo := repository.NewBookingRepository(database)
	booking, details, passengers := newBooking("archive-race", &agent.ID, admin.ID, time.Now().UTC())

	tx, err := database.Beginx()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`UPDATE booking_rooms SET archived_at = CURRENT_TIMESTAMP WHERE id = 'fixture-room'`); err != nil {
		t.Fatalf("archive room: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- repo.Create(booking, details, passengers, nil)
	}()

	select {
	case err := <-done:
		t.Fatalf("selection finished while the archive was uncommitted: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit archive: %v", err)
	}
	if err := <-done; !errors.Is(err, repository.ErrRoomArchived) {
		t.Fatalf("Create() error = %v, want ErrRoomArchived", err)
	}
}
