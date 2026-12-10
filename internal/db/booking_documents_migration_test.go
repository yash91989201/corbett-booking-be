package db

import (
	"strings"
	"testing"
)

func TestBookingDocumentsMigrationSchema(t *testing.T) {
	database := openMigratedDatabase(t, 0)
	assertTableExists(t, database, "booking_documents", true)
	for _, column := range []string{
		"id", "passenger_id", "side", "object_key", "media_type", "size",
		"state", "expires_at", "created_at", "updated_at",
	} {
		assertColumnExists(t, database, "booking_documents", column)
	}

	seedBookingUsers(t, database)
	insertBooking(t, database, "document-booking", "mig-agent")
	insertDetails(t, database, "document-booking")
	insertPassenger(t, database, "document-passenger", "document-booking", 1)

	mustExec(t, database, `INSERT INTO booking_documents (id, side, media_type, size, state, expires_at)
		VALUES ('staged-doc', 'FRONT', 'image/png', 40960, 'STAGING', now() + interval '15 minutes')`)
	var objectKey string
	if err := database.QueryRow(`SELECT object_key FROM booking_documents WHERE id = 'staged-doc'`).Scan(&objectKey); err != nil {
		t.Fatalf("read generated object key: %v", err)
	}
	if objectKey != "booking-documents/staged-doc/FRONT" {
		t.Fatalf("object_key = %q", objectKey)
	}

	mustExec(t, database, `UPDATE booking_documents
		SET state = 'ATTACHED', passenger_id = 'document-passenger', expires_at = NULL
		WHERE id = 'staged-doc'`)
	execFails(t, database, `INSERT INTO booking_documents (id, passenger_id, side, media_type, size, state)
		VALUES ('duplicate-doc', 'document-passenger', 'FRONT', 'image/png', 40960, 'ATTACHED')`)
	execFails(t, database, `DELETE FROM booking_passengers WHERE id = 'document-passenger'`)

	for _, test := range []struct {
		name  string
		query string
	}{
		{name: "staging without deadline", query: `INSERT INTO booking_documents (id, side, media_type, size, state)
			VALUES ('no-deadline', 'BACK', 'image/png', 40960, 'STAGING')`},
		{name: "attached without passenger", query: `INSERT INTO booking_documents (id, side, media_type, size, state)
			VALUES ('no-passenger', 'BACK', 'image/png', 40960, 'ATTACHED')`},
		{name: "detached with passenger", query: `INSERT INTO booking_documents (id, passenger_id, side, media_type, size, state)
			VALUES ('still-passenger', 'document-passenger', 'BACK', 'image/png', 40960, 'DETACHED')`},
		{name: "unknown side", query: `INSERT INTO booking_documents (id, side, media_type, size, state, expires_at)
			VALUES ('bad-side', 'MIDDLE', 'image/png', 40960, 'STAGING', now())`},
		{name: "unsupported media", query: `INSERT INTO booking_documents (id, side, media_type, size, state, expires_at)
			VALUES ('bad-media', 'BACK', 'image/gif', 40960, 'STAGING', now())`},
		{name: "empty size", query: `INSERT INTO booking_documents (id, side, media_type, size, state, expires_at)
			VALUES ('empty-size', 'BACK', 'image/png', 0, 'STAGING', now())`},
		{name: "oversized", query: `INSERT INTO booking_documents (id, side, media_type, size, state, expires_at)
			VALUES ('oversized', 'BACK', 'image/png', 8388609, 'STAGING', now())`},
		{name: "unknown state", query: `INSERT INTO booking_documents (id, side, media_type, size, state, expires_at)
			VALUES ('bad-state', 'BACK', 'image/png', 40960, 'PENDING', now())`},
		{name: "unknown passenger", query: `INSERT INTO booking_documents (id, passenger_id, side, media_type, size, state)
			VALUES ('missing-passenger', 'missing', 'BACK', 'image/png', 40960, 'ATTACHED')`},
	} {
		t.Run(test.name, func(t *testing.T) {
			execFails(t, database, test.query)
		})
	}
}

func TestBookingDocumentsMigrationUpgradesExistingBookings(t *testing.T) {
	database := openMigratedDatabase(t, 5)
	seedBookingUsers(t, database)
	insertBooking(t, database, "existing-booking", "mig-agent")
	// Schema 5 still stores free-text labels; migration 011 backfills them.
	mustExec(t, database, `INSERT INTO booking_details (booking_id, check_in, check_out, room_count, stay_name, room_name)
		VALUES ('existing-booking', '2026-12-10', '2026-12-12', 2, 'Corbett Stay', 'Room 2')`)
	insertPassenger(t, database, "existing-passenger", "existing-booking", 1)

	if err := RunMigrations(database); err != nil {
		t.Fatalf("apply documents migration: %v", err)
	}
	assertTableExists(t, database, "booking_documents", true)
	var name string
	if err := database.QueryRow(`SELECT name FROM bookings WHERE id = 'existing-booking'`).Scan(&name); err != nil {
		t.Fatalf("existing booking after upgrade: %v", err)
	}
	if name != "Booking existing-booking" {
		t.Fatalf("existing booking name = %q", name)
	}

	mustExec(t, database, `INSERT INTO booking_documents (id, passenger_id, side, media_type, size, state)
		VALUES ('upgraded-doc', 'existing-passenger', 'BACK', 'image/jpeg', 40960, 'ATTACHED')`)
	var key string
	if err := database.QueryRow(`SELECT object_key FROM booking_documents WHERE id = 'upgraded-doc'`).Scan(&key); err != nil {
		t.Fatalf("document after upgrade: %v", err)
	}
	if !strings.HasSuffix(key, "/BACK") {
		t.Fatalf("object_key = %q", key)
	}
}

func TestBookingDocumentsMigrationRollback(t *testing.T) {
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
	assertTableExists(t, database, "booking_documents", false)
	assertTableExists(t, database, "bookings", true)
}
