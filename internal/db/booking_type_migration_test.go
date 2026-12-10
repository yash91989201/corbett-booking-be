package db

import (
	"database/sql"
	"testing"
)

func TestBookingTypeMigrationColumnAndLegacyRow(t *testing.T) {
	database := openMigratedDatabase(t, 9)
	seedBookingUsers(t, database)
	insertBooking(t, database, "legacy-type-booking", "mig-agent")

	if err := RunMigrations(database); err != nil {
		t.Fatalf("apply booking type migration: %v", err)
	}

	assertColumnExists(t, database, "bookings", "booking_type")
	var bookingType sql.NullString
	if err := database.QueryRow(`SELECT booking_type FROM bookings WHERE id = 'legacy-type-booking'`).Scan(&bookingType); err != nil {
		t.Fatalf("read legacy booking_type: %v", err)
	}
	if bookingType.Valid {
		t.Fatalf("legacy booking_type = %q, want NULL", bookingType.String)
	}

	// New rows default to NULL, and the two supported values are accepted.
	insertBooking(t, database, "typed-booking", "mig-agent")
	if err := database.QueryRow(`SELECT booking_type FROM bookings WHERE id = 'typed-booking'`).Scan(&bookingType); err != nil {
		t.Fatalf("read default booking_type: %v", err)
	}
	if bookingType.Valid {
		t.Fatalf("default booking_type = %q, want NULL", bookingType.String)
	}
	for _, value := range []string{"indian", "foreigner"} {
		mustExec(t, database, `UPDATE bookings SET booking_type = $1 WHERE id = 'typed-booking'`, value)
		var got string
		if err := database.QueryRow(`SELECT booking_type FROM bookings WHERE id = 'typed-booking'`).Scan(&got); err != nil {
			t.Fatalf("read booking_type %q: %v", value, err)
		}
		if got != value {
			t.Fatalf("booking_type = %q, want %q", got, value)
		}
	}
	for _, value := range []string{"INDIAN", "", "other"} {
		execFails(t, database, `UPDATE bookings SET booking_type = $1 WHERE id = 'typed-booking'`, value)
	}
}

func TestBookingTypeMigrationRollbackKeepsBookings(t *testing.T) {
	database := openMigratedDatabase(t, 10)
	seedBookingUsers(t, database)
	insertBooking(t, database, "rollback-type-booking", "mig-agent")
	mustExec(t, database, `UPDATE bookings SET booking_type = 'indian' WHERE id = 'rollback-type-booking'`)

	if err := MigrateDown(database); err != nil {
		t.Fatalf("roll back booking type migration: %v", err)
	}

	assertColumnMissing(t, database, "bookings", "booking_type")
	var count int
	if err := database.QueryRow(`SELECT COUNT(*) FROM bookings WHERE id = 'rollback-type-booking'`).Scan(&count); err != nil {
		t.Fatalf("count bookings after rollback: %v", err)
	}
	if count != 1 {
		t.Fatalf("bookings after rollback = %d, want 1", count)
	}
}
