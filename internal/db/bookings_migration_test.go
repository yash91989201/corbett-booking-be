package db

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/yash91989201/corbett-booking-be/internal/testpostgres"
)

func openMigratedDatabase(t *testing.T, upTo int64) *sql.DB {
	t.Helper()
	configured, err := Init(testpostgres.DatabaseURL(t))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	database := configured.DB
	t.Cleanup(func() { _ = database.Close() })
	if upTo > 0 {
		if err := setupGoose(); err != nil {
			t.Fatalf("set up goose: %v", err)
		}
		if err := goose.UpTo(database, ".", upTo); err != nil {
			t.Fatalf("migrate to version %d: %v", upTo, err)
		}
		return database
	}
	if err := RunMigrations(database); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	return database
}

func mustExec(t *testing.T, database *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := database.Exec(query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

func execFails(t *testing.T, database *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := database.Exec(query, args...); err == nil {
		t.Fatalf("exec %q succeeded, want an error", query)
	}
}

func seedBookingUsers(t *testing.T, database *sql.DB) {
	t.Helper()
	mustExec(t, database, `INSERT INTO users (id, email, name, role) VALUES
		('mig-admin', 'mig-admin@example.com', 'Admin', 'admin'),
		('mig-agent', 'mig-agent@example.com', 'Agent', 'agent')`)
}

func insertBooking(t *testing.T, database *sql.DB, id, agentID string) {
	t.Helper()
	mustExec(t, database, `INSERT INTO bookings (
			id, name, agent_id, created_by_admin_id, scheduled_at
		) VALUES ($1, $2, $3, 'mig-admin', '2026-12-10T04:30:00.123Z')`, id, "Booking "+id, nullable(agentID))
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func insertDetails(t *testing.T, database *sql.DB, bookingID string) {
	t.Helper()
	mustExec(t, database, `INSERT INTO booking_stays (id, name) VALUES ('fixture-stay', 'Fixture Stay')
		ON CONFLICT (id) DO NOTHING`)
	mustExec(t, database, `INSERT INTO booking_rooms (id, stay_id, name) VALUES ('fixture-room', 'fixture-stay', 'Fixture Room')
		ON CONFLICT (id) DO NOTHING`)
	mustExec(t, database, `INSERT INTO booking_details (
			booking_id, check_in, check_out, room_count, room_id
		) VALUES ($1, '2026-12-10', '2026-12-12', 2, 'fixture-room')`, bookingID)
}

func insertPassenger(t *testing.T, database *sql.DB, id, bookingID string, position int) {
	t.Helper()
	mustExec(t, database, `INSERT INTO booking_passengers (
			id, booking_id, position, name, gender, age, pax_category,
			tourist_type, nationality, id_type, id_value_encrypted, id_value_key_id
		) VALUES ($1, $2, $3, 'Asha', 'FEMALE', 30, 'indian',
			'INDIA_SAARC_OCI', 'India', 'AADHAAR', 'ciphertext', 'key-v1')`, id, bookingID, position)
}

func TestBookingsMigrationCreatesSchema(t *testing.T) {
	database := openMigratedDatabase(t, 0)

	for table, want := range map[string]bool{
		"bookings": true, "booking_details": true, "booking_passengers": true,
	} {
		assertTableExists(t, database, table, want)
	}
	for _, column := range []string{
		"id", "name", "agent_id", "created_by_admin_id", "status", "scheduled_at",
		"settings", "agent_feedback", "config_revision", "created_at", "updated_at",
	} {
		assertColumnExists(t, database, "bookings", column)
	}
	for _, column := range []string{
		"booking_id", "check_in", "check_out", "room_count", "room_id",
	} {
		assertColumnExists(t, database, "booking_details", column)
	}
	for _, column := range []string{
		"id", "booking_id", "position", "name", "gender", "age", "pax_category",
		"tourist_type", "nationality", "id_type", "id_value_encrypted", "id_value_key_id",
	} {
		assertColumnExists(t, database, "booking_passengers", column)
	}

	seedBookingUsers(t, database)
	insertBooking(t, database, "schema-booking", "mig-agent")
	insertDetails(t, database, "schema-booking")
	insertPassenger(t, database, "schema-passenger", "schema-booking", 1)

	var scheduled string
	if err := database.QueryRow(`SELECT to_char(scheduled_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.MS') FROM bookings WHERE id = 'schema-booking'`).Scan(&scheduled); err != nil {
		t.Fatalf("read scheduled_at: %v", err)
	}
	if scheduled != "2026-12-10T04:30:00.123" {
		t.Fatalf("scheduled_at = %q", scheduled)
	}
}

func TestBookingsMigrationUpgradesPopulatedStaffDatabase(t *testing.T) {
	database := openMigratedDatabase(t, 4)
	mustExec(t, database, `INSERT INTO users (id, email, name, role) VALUES
		('kept-admin', 'kept-admin@example.com', 'Kept Admin', 'admin')`)
	mustExec(t, database, `INSERT INTO admin_audit_events (
			id, actor_user_id, action, target_type, target_id, metadata, created_at
		) VALUES ('kept-event', 'kept-admin', 'account.updated', 'user', 'kept-admin', '{}', CURRENT_TIMESTAMP)`)

	if err := RunMigrations(database); err != nil {
		t.Fatalf("apply bookings migration: %v", err)
	}

	var email, action string
	if err := database.QueryRow(`SELECT email FROM users WHERE id = 'kept-admin'`).Scan(&email); err != nil {
		t.Fatalf("staff user after upgrade: %v", err)
	}
	if err := database.QueryRow(`SELECT action FROM admin_audit_events WHERE id = 'kept-event'`).Scan(&action); err != nil {
		t.Fatalf("audit event after upgrade: %v", err)
	}
	if email != "kept-admin@example.com" || action != "account.updated" {
		t.Fatalf("existing rows changed: email=%q action=%q", email, action)
	}

	insertBooking(t, database, "upgraded-booking", "")
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM bookings WHERE id = 'upgraded-booking'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("new booking after upgrade count = %d, %v", count, err)
	}
}

func TestBookingsMigrationConstraints(t *testing.T) {
	database := openMigratedDatabase(t, 0)
	seedBookingUsers(t, database)
	insertBooking(t, database, "constraint-booking", "mig-agent")
	insertDetails(t, database, "constraint-booking")
	insertPassenger(t, database, "constraint-passenger", "constraint-booking", 1)

	tests := []struct {
		name  string
		query string
		args  []any
	}{
		{name: "invalid status", query: `UPDATE bookings SET status = 'DONE' WHERE id = 'constraint-booking'`},
		{name: "blank name", query: `UPDATE bookings SET name = '   ' WHERE id = 'constraint-booking'`},
		{name: "zero revision", query: `UPDATE bookings SET config_revision = 0 WHERE id = 'constraint-booking'`},
		{name: "long feedback", query: `UPDATE bookings SET agent_feedback = $1 WHERE id = 'constraint-booking'`, args: []any{strings.Repeat("x", 2001)}},
		{name: "settings array", query: `UPDATE bookings SET settings = '[]'::jsonb WHERE id = 'constraint-booking'`},
		{name: "zero rooms", query: `UPDATE booking_details SET room_count = 0 WHERE booking_id = 'constraint-booking'`},
		{name: "four rooms", query: `UPDATE booking_details SET room_count = 4 WHERE booking_id = 'constraint-booking'`},
		{name: "same stay dates", query: `UPDATE booking_details SET check_out = check_in WHERE booking_id = 'constraint-booking'`},
		{name: "reversed stay dates", query: `UPDATE booking_details SET check_out = '2026-12-09' WHERE booking_id = 'constraint-booking'`},
		{name: "position zero", query: `UPDATE booking_passengers SET position = 0 WHERE id = 'constraint-passenger'`},
		{name: "position seven", query: `UPDATE booking_passengers SET position = 7 WHERE id = 'constraint-passenger'`},
		{name: "negative age", query: `UPDATE booking_passengers SET age = -1 WHERE id = 'constraint-passenger'`},
		{name: "senior under sixty", query: `UPDATE booking_passengers SET pax_category = 'senior_citizen', age = 59 WHERE id = 'constraint-passenger'`},
		{name: "invalid gender", query: `UPDATE booking_passengers SET gender = 'UNKNOWN' WHERE id = 'constraint-passenger'`},
		{name: "invalid category", query: `UPDATE booking_passengers SET pax_category = 'vip' WHERE id = 'constraint-passenger'`},
		{name: "invalid tourist type", query: `UPDATE booking_passengers SET tourist_type = 'ALIEN' WHERE id = 'constraint-passenger'`},
		{name: "invalid id type", query: `UPDATE booking_passengers SET id_type = 'DRIVING_LICENCE' WHERE id = 'constraint-passenger'`},
		{name: "ciphertext without key", query: `UPDATE booking_passengers SET id_value_key_id = NULL WHERE id = 'constraint-passenger'`},
		{name: "key without ciphertext", query: `UPDATE booking_passengers SET id_value_encrypted = NULL WHERE id = 'constraint-passenger'`},
		{name: "unknown booking details", query: `INSERT INTO booking_details (booking_id, check_in, check_out, room_count, room_id)
			VALUES ('missing-booking', '2026-12-10', '2026-12-11', 1, 'fixture-room')`},
		{name: "unknown room", query: `UPDATE booking_details SET room_id = 'missing-room' WHERE booking_id = 'constraint-booking'`},
		{name: "unknown booking passenger", query: `INSERT INTO booking_passengers (id, booking_id, position, name, gender, age, pax_category, tourist_type, nationality, id_type)
			VALUES ('missing-passenger', 'missing-booking', 1, 'A', 'MALE', 30, 'indian', 'INDIA_SAARC_OCI', 'India', 'PASSPORT')`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			execFails(t, database, test.query, test.args...)
		})
	}

	mustExec(t, database, `UPDATE booking_passengers SET pax_category = 'senior_citizen', age = 60 WHERE id = 'constraint-passenger'`)
	execFails(t, database, `INSERT INTO booking_passengers (id, booking_id, position, name, gender, age, pax_category, tourist_type, nationality, id_type)
		VALUES ('duplicate-position', 'constraint-booking', 1, 'B', 'MALE', 30, 'indian', 'INDIA_SAARC_OCI', 'India', 'PASSPORT')`)
}

func TestBookingsMigrationStaffDeletionAndCascades(t *testing.T) {
	database := openMigratedDatabase(t, 0)
	seedBookingUsers(t, database)
	insertBooking(t, database, "cascade-booking", "mig-agent")
	insertDetails(t, database, "cascade-booking")
	insertPassenger(t, database, "cascade-passenger", "cascade-booking", 1)

	mustExec(t, database, `DELETE FROM users WHERE id = 'mig-agent'`)
	var agentID sql.NullString
	if err := database.QueryRow(`SELECT agent_id FROM bookings WHERE id = 'cascade-booking'`).Scan(&agentID); err != nil {
		t.Fatalf("booking after agent deletion: %v", err)
	}
	if agentID.Valid {
		t.Fatalf("agent_id = %q, want NULL", agentID.String)
	}

	mustExec(t, database, `DELETE FROM users WHERE id = 'mig-admin'`)
	var creator string
	if err := database.QueryRow(`SELECT created_by_admin_id FROM bookings WHERE id = 'cascade-booking'`).Scan(&creator); err != nil {
		t.Fatalf("booking after creator deletion: %v", err)
	}
	if creator != "mig-admin" {
		t.Fatalf("created_by_admin_id = %q, want mig-admin", creator)
	}

	mustExec(t, database, `DELETE FROM bookings WHERE id = 'cascade-booking'`)
	for table, query := range map[string]string{
		"booking_details":    `SELECT COUNT(*) FROM booking_details WHERE booking_id = 'cascade-booking'`,
		"booking_passengers": `SELECT COUNT(*) FROM booking_passengers WHERE booking_id = 'cascade-booking'`,
	} {
		var count int
		if err := database.QueryRow(query).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if count != 0 {
			t.Fatalf("%s rows after booking deletion = %d, want 0", table, count)
		}
	}
}

func TestBookingsMigrationRollback(t *testing.T) {
	database := openMigratedDatabase(t, 8)
	if err := MigrateDown(database); err != nil {
		t.Fatalf("roll back run records migration: %v", err)
	}
	if err := MigrateDown(database); err != nil {
		t.Fatalf("roll back change history migration: %v", err)
	}
	if err := MigrateDown(database); err != nil {
		t.Fatalf("roll back documents migration: %v", err)
	}
	if err := MigrateDown(database); err != nil {
		t.Fatalf("roll back bookings migration: %v", err)
	}
	for _, table := range []string{"bookings", "booking_details", "booking_passengers"} {
		assertTableExists(t, database, table, false)
	}
}
