package db

import (
	"database/sql"
	"testing"
	"time"
)

const legacyTriggerSettings = `{"auto_trigger_start_at":"2026-12-10T04:00:00.123Z","auto_trigger_end_at":"2026-12-10T05:00:00.456Z","booking_alert_minutes":30,"ensure_opened_minutes":15,"otp_path":"reuse"}`

var (
	legacyTriggerStart = time.Date(2026, 12, 10, 4, 0, 0, 123000000, time.UTC)
	legacyTriggerEnd   = time.Date(2026, 12, 10, 5, 0, 0, 456000000, time.UTC)
)

func insertLegacyTriggerBooking(t *testing.T, database *sql.DB, id, settings string) {
	t.Helper()
	insertBooking(t, database, id, "mig-agent")
	mustExec(t, database, `UPDATE bookings SET settings = $2::jsonb WHERE id = $1`, id, settings)
}

func TestBookingTimingLeadsMigrationArchivesTriggers(t *testing.T) {
	database := openMigratedDatabase(t, 12)
	seedBookingUsers(t, database)
	insertLegacyTriggerBooking(t, database, "mig-legacy", legacyTriggerSettings)
	insertLegacyTriggerBooking(t, database, "mig-clean", `{"ensure_opened_minutes":15,"otp_path":"fresh"}`)

	if err := RunMigrations(database); err != nil {
		t.Fatalf("apply timing leads migration: %v", err)
	}

	var hasStart, hasEnd, hasAlert, hasEnsure bool
	var alert, ensure int
	var otpPath string
	if err := database.QueryRow(`SELECT settings ? 'auto_trigger_start_at',
			settings ? 'auto_trigger_end_at', settings ? 'booking_alert_minutes',
			settings ? 'ensure_opened_minutes',
			COALESCE((settings ->> 'booking_alert_minutes')::int, -1),
			COALESCE((settings ->> 'ensure_opened_minutes')::int, -1),
			COALESCE(settings ->> 'otp_path', '')
		FROM bookings WHERE id = 'mig-legacy'`).
		Scan(&hasStart, &hasEnd, &hasAlert, &hasEnsure, &alert, &ensure, &otpPath); err != nil {
		t.Fatalf("read migrated settings: %v", err)
	}
	if hasStart || hasEnd {
		t.Fatalf("legacy trigger keys remain in settings")
	}
	if !hasAlert || alert != 30 || !hasEnsure || ensure != 15 || otpPath != "reuse" {
		t.Fatalf("other settings changed: alert=%d ensure=%d otp=%q", alert, ensure, otpPath)
	}

	var start, end time.Time
	if err := database.QueryRow(`SELECT auto_trigger_start_at, auto_trigger_end_at
		FROM booking_legacy_triggers WHERE booking_id = 'mig-legacy'`).
		Scan(&start, &end); err != nil {
		t.Fatalf("read archived triggers: %v", err)
	}
	if !start.Equal(legacyTriggerStart) || !end.Equal(legacyTriggerEnd) {
		t.Fatalf("archived triggers = %v, %v; want %v, %v", start, end, legacyTriggerStart, legacyTriggerEnd)
	}

	var archived int
	if err := database.QueryRow(`SELECT COUNT(*) FROM booking_legacy_triggers
		WHERE booking_id = 'mig-clean'`).Scan(&archived); err != nil {
		t.Fatalf("count clean archive rows: %v", err)
	}
	if archived != 0 {
		t.Fatalf("clean booking archived %d rows, want 0", archived)
	}
}

func TestBookingTimingLeadsMigrationRollbackRestoresTriggers(t *testing.T) {
	database := openMigratedDatabase(t, 12)
	seedBookingUsers(t, database)
	insertLegacyTriggerBooking(t, database, "mig-legacy", legacyTriggerSettings)

	if err := RunMigrations(database); err != nil {
		t.Fatalf("apply timing leads migration: %v", err)
	}
	// Roll back the agent-runs migration too before checking the restore.
	for i := 0; i < 2; i++ {
		if err := MigrateDown(database); err != nil {
			t.Fatalf("roll back newer migration %d: %v", i+1, err)
		}
	}

	assertTableExists(t, database, "booking_legacy_triggers", false)

	var start, end time.Time
	if err := database.QueryRow(`SELECT (settings ->> 'auto_trigger_start_at')::timestamptz,
			(settings ->> 'auto_trigger_end_at')::timestamptz
		FROM bookings WHERE id = 'mig-legacy'`).
		Scan(&start, &end); err != nil {
		t.Fatalf("read restored triggers: %v", err)
	}
	if !start.Equal(legacyTriggerStart) || !end.Equal(legacyTriggerEnd) {
		t.Fatalf("restored triggers = %v, %v; want %v, %v", start, end, legacyTriggerStart, legacyTriggerEnd)
	}
}
