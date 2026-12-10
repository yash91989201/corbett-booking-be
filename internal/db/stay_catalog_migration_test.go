package db

import (
	"testing"
)

func TestStayRoomCatalogMigrationBackfill(t *testing.T) {
	database := openMigratedDatabase(t, 10)
	seedBookingUsers(t, database)
	for _, id := range []string{"catalog-b1", "catalog-b2", "catalog-b3"} {
		insertBooking(t, database, id, "mig-agent")
	}
	mustExec(t, database, `INSERT INTO booking_details (booking_id, check_in, check_out, room_count, stay_name, room_name) VALUES
		('catalog-b1', '2026-12-10', '2026-12-11', 1, '  Dhikala FRH ', 'FRH Room'),
		('catalog-b2', '2026-12-10', '2026-12-11', 1, 'Gairal', 'FRH Room'),
		('catalog-b3', '2026-12-10', '2026-12-11', 2, 'dhikala   frh', 'frh room')`)

	if err := RunMigrations(database); err != nil {
		t.Fatalf("apply stay catalog migration: %v", err)
	}

	assertTableExists(t, database, "booking_stays", true)
	assertTableExists(t, database, "booking_rooms", true)
	assertColumnExists(t, database, "booking_details", "room_id")
	assertColumnMissing(t, database, "booking_details", "stay_name")
	assertColumnMissing(t, database, "booking_details", "room_name")

	// Both stays exist, and the same room name is a separate record per stay.
	var stays, rooms int
	if err := database.QueryRow(`SELECT count(*) FROM booking_stays`).Scan(&stays); err != nil {
		t.Fatal(err)
	}
	if err := database.QueryRow(`SELECT count(*) FROM booking_rooms`).Scan(&rooms); err != nil {
		t.Fatal(err)
	}
	if stays != 2 || rooms != 2 {
		t.Fatalf("catalog = %d stays, %d rooms; want 2 and 2", stays, rooms)
	}

	// Every legacy booking is linked, and spelling variants share one room.
	var linked int
	if err := database.QueryRow(`SELECT count(*) FROM booking_details WHERE room_id IS NOT NULL`).Scan(&linked); err != nil {
		t.Fatal(err)
	}
	if linked != 3 {
		t.Fatalf("linked details = %d, want 3", linked)
	}
	var shared int
	if err := database.QueryRow(`
		SELECT count(*) FROM booking_details
		WHERE room_id = (SELECT room_id FROM booking_details WHERE booking_id = 'catalog-b1')
			AND booking_id IN ('catalog-b1', 'catalog-b3')`).Scan(&shared); err != nil {
		t.Fatal(err)
	}
	if shared != 2 {
		t.Fatalf("spelling variants linked = %d, want 2", shared)
	}
	var checkIn, checkOut string
	var roomCount int
	if err := database.QueryRow(`
		SELECT to_char(check_in, 'YYYY-MM-DD'), to_char(check_out, 'YYYY-MM-DD'), room_count
		FROM booking_details WHERE booking_id = 'catalog-b3'
	`).Scan(&checkIn, &checkOut, &roomCount); err != nil {
		t.Fatal(err)
	}
	if checkIn != "2026-12-10" || checkOut != "2026-12-11" || roomCount != 2 {
		t.Fatalf("migrated stay = %s to %s, %d rooms", checkIn, checkOut, roomCount)
	}

	// The display name is the most-used spelling.
	var display string
	if err := database.QueryRow(`
		SELECT rooms.name FROM booking_rooms AS rooms
		JOIN booking_stays AS stays ON stays.id = rooms.stay_id
		WHERE lower(stays.name) = 'dhikala frh'`).Scan(&display); err != nil {
		t.Fatal(err)
	}
	if display != "FRH Room" {
		t.Fatalf("display room name = %q, want the most-used spelling", display)
	}

	// Uniqueness ignores case and surrounding spaces within a stay.
	execFails(t, database, `INSERT INTO booking_stays (id, name) VALUES ('dup-stay', ' gairal ')`)
	var gairalID string
	if err := database.QueryRow(`SELECT id FROM booking_stays WHERE name = 'Gairal'`).Scan(&gairalID); err != nil {
		t.Fatal(err)
	}
	execFails(t, database, `INSERT INTO booking_rooms (id, stay_id, name) VALUES ('dup-room', $1, 'frh room')`, gairalID)
	// A room name used by another stay is a distinct, accepted record.
	mustExec(t, database, `INSERT INTO booking_stays (id, name) VALUES ('kalagarh', 'Kalagarh')`)
	mustExec(t, database, `INSERT INTO booking_rooms (id, stay_id, name) VALUES ('other-room', 'kalagarh', 'Frh room')`)
}

func TestStayRoomCatalogMigrationRollbackRestoresLabels(t *testing.T) {
	database := openMigratedDatabase(t, 10)
	seedBookingUsers(t, database)
	insertBooking(t, database, "catalog-rollback", "mig-agent")
	mustExec(t, database, `INSERT INTO booking_details (booking_id, check_in, check_out, room_count, stay_name, room_name)
		VALUES ('catalog-rollback', '2026-12-10', '2026-12-11', 1, ' Dhikala FRH ', 'FRH Room')`)

	if err := RunMigrations(database); err != nil {
		t.Fatalf("apply stay catalog migration: %v", err)
	}
	// Roll back the newer test-runs migration before the catalog migration.
	if err := MigrateDown(database); err != nil {
		t.Fatalf("roll back test runs migration: %v", err)
	}
	if err := MigrateDown(database); err != nil {
		t.Fatalf("roll back stay catalog migration: %v", err)
	}

	var stayName, roomName string
	if err := database.QueryRow(`SELECT stay_name, room_name FROM booking_details WHERE booking_id = 'catalog-rollback'`).
		Scan(&stayName, &roomName); err != nil {
		t.Fatalf("read restored labels: %v", err)
	}
	if stayName != "Dhikala FRH" || roomName != "FRH Room" {
		t.Fatalf("restored labels = %q / %q", stayName, roomName)
	}
	assertColumnMissing(t, database, "booking_details", "room_id")
	assertTableExists(t, database, "booking_rooms", false)
	assertTableExists(t, database, "booking_stays", false)
}
