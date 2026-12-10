package db

import (
	"database/sql"
	"strings"
	"testing"
)

func insertChangeEvent(t *testing.T, database *sql.DB, bookingID, actorID, actorRole, changes string) {
	t.Helper()
	mustExec(t, database, `INSERT INTO booking_change_events (booking_id, actor_id, actor_role, changes)
		VALUES ($1, $2, $3, $4::jsonb)`, bookingID, actorID, actorRole, changes)
}

func assertChangeEventIndex(t *testing.T, database *sql.DB, name, columns string) {
	t.Helper()
	var indexdef string
	if err := database.QueryRow(`SELECT indexdef FROM pg_indexes WHERE schemaname = 'public' AND indexname = $1`, name).Scan(&indexdef); err != nil {
		t.Fatalf("index %s: %v", name, err)
	}
	if !strings.Contains(indexdef, columns) {
		t.Fatalf("index %s definition = %q, want columns %q", name, indexdef, columns)
	}
}

func TestBookingChangeEventsMigrationSchema(t *testing.T) {
	database := openMigratedDatabase(t, 0)
	assertTableExists(t, database, "booking_change_events", true)
	for _, column := range []string{
		"id", "booking_id", "actor_id", "actor_role", "occurred_at", "changes",
	} {
		assertColumnExists(t, database, "booking_change_events", column)
	}

	seedBookingUsers(t, database)
	insertBooking(t, database, "changes-booking", "mig-agent")
	insertChangeEvent(t, database, "changes-booking", "mig-admin", "admin", `[{"field":"status","operation":"update"}]`)

	for _, test := range []struct {
		name  string
		query string
	}{
		{name: "changes object", query: `INSERT INTO booking_change_events (booking_id, actor_id, actor_role, changes)
			VALUES ('changes-booking', 'mig-admin', 'admin', '{}'::jsonb)`},
		{name: "changes scalar", query: `INSERT INTO booking_change_events (booking_id, actor_id, actor_role, changes)
			VALUES ('changes-booking', 'mig-admin', 'admin', '"update"'::jsonb)`},
		{name: "unknown booking", query: `INSERT INTO booking_change_events (booking_id, actor_id, actor_role, changes)
			VALUES ('missing-booking', 'mig-admin', 'admin', '[]'::jsonb)`},
	} {
		t.Run(test.name, func(t *testing.T) {
			execFails(t, database, test.query)
		})
	}
}

func TestBookingChangeEventsMigrationIndexes(t *testing.T) {
	database := openMigratedDatabase(t, 0)
	assertChangeEventIndex(t, database, "idx_booking_change_events_booking_id_id", "(booking_id, id)")
	assertChangeEventIndex(t, database, "idx_booking_change_events_occurred_at", "(occurred_at)")
}

func TestBookingChangeEventsMigrationCascade(t *testing.T) {
	database := openMigratedDatabase(t, 0)
	seedBookingUsers(t, database)
	insertBooking(t, database, "cascade-changes-booking", "mig-agent")
	insertDetails(t, database, "cascade-changes-booking")
	insertPassenger(t, database, "cascade-changes-passenger", "cascade-changes-booking", 1)
	insertChangeEvent(t, database, "cascade-changes-booking", "mig-admin", "admin", `[{"field":"status","operation":"update"}]`)

	mustExec(t, database, `DELETE FROM bookings WHERE id = 'cascade-changes-booking'`)
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM booking_change_events WHERE booking_id = 'cascade-changes-booking'`).Scan(&count); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if count != 0 {
		t.Fatalf("events after booking deletion = %d, want 0", count)
	}
}

func TestBookingChangeEventsMigrationActorRetention(t *testing.T) {
	database := openMigratedDatabase(t, 0)
	seedBookingUsers(t, database)
	insertBooking(t, database, "actor-booking", "mig-agent")
	insertChangeEvent(t, database, "actor-booking", "mig-admin", "admin", `[{"field":"status","operation":"update"}]`)

	mustExec(t, database, `DELETE FROM users`)
	var actorID, actorRole string
	if err := database.QueryRow(`SELECT actor_id, actor_role FROM booking_change_events WHERE booking_id = 'actor-booking'`).Scan(&actorID, &actorRole); err != nil {
		t.Fatalf("event after staff deletion: %v", err)
	}
	if actorID != "mig-admin" || actorRole != "admin" {
		t.Fatalf("event attribution = %q/%q, want mig-admin/admin", actorID, actorRole)
	}
}

func TestBookingChangeEventsMigrationRollback(t *testing.T) {
	database := openMigratedDatabase(t, 8)
	if err := MigrateDown(database); err != nil {
		t.Fatalf("roll back run records migration: %v", err)
	}
	if err := MigrateDown(database); err != nil {
		t.Fatalf("roll back change events migration: %v", err)
	}
	assertTableExists(t, database, "booking_change_events", false)
	assertTableExists(t, database, "bookings", true)
}

func TestBookingChangeEventsMigrationUpgradesExistingBookings(t *testing.T) {
	database := openMigratedDatabase(t, 6)
	seedBookingUsers(t, database)
	insertBooking(t, database, "existing-changes-booking", "mig-agent")

	if err := RunMigrations(database); err != nil {
		t.Fatalf("apply change events migration: %v", err)
	}
	assertTableExists(t, database, "booking_change_events", true)
	var name string
	if err := database.QueryRow(`SELECT name FROM bookings WHERE id = 'existing-changes-booking'`).Scan(&name); err != nil {
		t.Fatalf("existing booking after upgrade: %v", err)
	}
	if name != "Booking existing-changes-booking" {
		t.Fatalf("existing booking name = %q", name)
	}

	insertChangeEvent(t, database, "existing-changes-booking", "mig-admin", "admin", `[{"field":"status","operation":"update"}]`)
}
