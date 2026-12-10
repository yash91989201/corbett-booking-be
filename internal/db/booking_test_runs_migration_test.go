package db

import (
	"database/sql"
	"testing"
)

func insertTestBooking(t *testing.T, database *sql.DB, id, sourceID, status string) {
	t.Helper()
	mustExec(t, database, `INSERT INTO bookings (
			id, name, created_by_admin_id, status, kind, source_booking_id, scheduled_at
		) VALUES ($1, $2, 'mig-admin', $3, 'TEST', $4, '2026-12-11T04:30:00.123Z')`,
		id, "Test "+id, status, sourceID)
}

func TestBookingTestRunsMigrationConstraintsAndSlots(t *testing.T) {
	database := openMigratedDatabase(t, 11)
	seedBookingUsers(t, database)
	insertBooking(t, database, "mig-source", "mig-agent")

	if err := RunMigrations(database); err != nil {
		t.Fatalf("apply test runs migration: %v", err)
	}

	var kind string
	var source sql.NullString
	if err := database.QueryRow(`SELECT kind, source_booking_id FROM bookings WHERE id = 'mig-source'`).
		Scan(&kind, &source); err != nil {
		t.Fatalf("read legacy kind: %v", err)
	}
	if kind != "REAL" || source.Valid {
		t.Fatalf("legacy kind = %q, source = %#v", kind, source)
	}

	// A test needs a source, and a source cannot be a test.
	execFails(t, database, `INSERT INTO bookings (id, name, created_by_admin_id, kind, scheduled_at)
		VALUES ('mig-no-source', 'Test', 'mig-admin', 'TEST', '2026-12-11T04:30:00Z')`)
	execFails(t, database, `INSERT INTO bookings (id, name, created_by_admin_id, kind, source_booking_id, scheduled_at)
		VALUES ('mig-real-source', 'Real', 'mig-admin', 'REAL', 'mig-source', '2026-12-11T04:30:00Z')`)

	insertTestBooking(t, database, "mig-test", "mig-source", "CREATED")
	mustExec(t, database, `INSERT INTO booking_test_slots (source_booking_id, slot, test_booking_id)
		VALUES ('mig-source', 1, 'mig-test')`)
	execFails(t, database, `INSERT INTO booking_test_slots (source_booking_id, slot, test_booking_id)
		VALUES ('mig-source', 1, 'mig-test')`)
	execFails(t, database, `INSERT INTO booking_test_slots (source_booking_id, slot, test_booking_id)
		VALUES ('mig-source', 4, NULL)`)

	// A deleted test leaves its slot allocated.
	mustExec(t, database, `DELETE FROM bookings WHERE id = 'mig-test'`)
	var slotTest sql.NullString
	if err := database.QueryRow(`SELECT test_booking_id FROM booking_test_slots
		WHERE source_booking_id = 'mig-source' AND slot = 1`).Scan(&slotTest); err != nil {
		t.Fatalf("read slot after test delete: %v", err)
	}
	if slotTest.Valid {
		t.Fatalf("slot still references %q", slotTest.String)
	}

	// The source cannot be deleted while a test references it.
	insertTestBooking(t, database, "mig-test-2", "mig-source", "TEST_COMPLETED")
	mustExec(t, database, `INSERT INTO booking_test_slots (source_booking_id, slot, test_booking_id)
		VALUES ('mig-source', 2, 'mig-test-2')`)
	execFails(t, database, `DELETE FROM bookings WHERE id = 'mig-source'`)
	mustExec(t, database, `DELETE FROM bookings WHERE id = 'mig-test-2'`)
	mustExec(t, database, `DELETE FROM bookings WHERE id = 'mig-source'`)
	var slots int
	if err := database.QueryRow(`SELECT COUNT(*) FROM booking_test_slots`).Scan(&slots); err != nil {
		t.Fatalf("count slots: %v", err)
	}
	if slots != 0 {
		t.Fatalf("slots after source delete = %d", slots)
	}

	execFails(t, database, `INSERT INTO bookings (id, name, created_by_admin_id, status, scheduled_at)
		VALUES ('mig-bad-status', 'Bad', 'mig-admin', 'UNKNOWN', '2026-12-11T04:30:00Z')`)
}

func TestBookingTestRunsMigrationRollbackDropsTests(t *testing.T) {
	database := openMigratedDatabase(t, 12)
	seedBookingUsers(t, database)
	insertBooking(t, database, "mig-source", "mig-agent")
	insertTestBooking(t, database, "mig-test", "mig-source", "TEST_COMPLETED")
	mustExec(t, database, `INSERT INTO booking_test_slots (source_booking_id, slot, test_booking_id)
		VALUES ('mig-source', 1, 'mig-test')`)

	if err := MigrateDown(database); err != nil {
		t.Fatalf("roll back test runs migration: %v", err)
	}

	assertColumnMissing(t, database, "bookings", "kind")
	assertColumnMissing(t, database, "bookings", "source_booking_id")
	assertTableExists(t, database, "booking_test_slots", false)
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM bookings WHERE id = 'mig-source'`).Scan(&count); err != nil {
		t.Fatalf("count remaining bookings: %v", err)
	}
	if count != 1 {
		t.Fatalf("remaining bookings = %d, want 1", count)
	}
	execFails(t, database, `INSERT INTO bookings (id, name, created_by_admin_id, status, scheduled_at)
		VALUES ('mig-old-status', 'Old', 'mig-admin', 'TEST_COMPLETED', '2026-12-11T04:30:00Z')`)
}
