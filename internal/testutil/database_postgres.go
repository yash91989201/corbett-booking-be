package testutil

import (
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/db"
	"github.com/yash91989201/corbett-booking-be/internal/testpostgres"
)

func NewDatabase(t testing.TB) *sqlx.DB {
	t.Helper()
	database, err := db.Init(testpostgres.DatabaseURL(t))
	if err != nil {
		t.Fatalf("initialize test database: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.RunMigrations(database.DB); err != nil {
		t.Fatalf("run test migrations: %v", err)
	}
	// A default catalog entry lets booking fixtures reference a valid room.
	if _, err := database.Exec(`INSERT INTO booking_stays (id, name) VALUES ('fixture-stay', 'Fixture Stay')`); err != nil {
		t.Fatalf("seed fixture stay: %v", err)
	}
	if _, err := database.Exec(`INSERT INTO booking_rooms (id, stay_id, name) VALUES ('fixture-room', 'fixture-stay', 'Fixture Room')`); err != nil {
		t.Fatalf("seed fixture room: %v", err)
	}
	return database
}
