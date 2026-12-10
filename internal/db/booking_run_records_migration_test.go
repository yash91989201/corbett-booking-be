package db

import (
	"database/sql"
	"slices"
	"testing"
)

func tableColumns(t *testing.T, database *sql.DB, table string) []string {
	t.Helper()
	rows, err := database.Query(`SELECT column_name FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = $1 ORDER BY ordinal_position`, table)
	if err != nil {
		t.Fatalf("query columns for %s: %v", table, err)
	}
	defer rows.Close()
	var columns []string
	for rows.Next() {
		var column string
		if err := rows.Scan(&column); err != nil {
			t.Fatalf("scan column for %s: %v", table, err)
		}
		columns = append(columns, column)
	}
	return columns
}

func TestBookingRunRecordsMigrationSchema(t *testing.T) {
	database := openMigratedDatabase(t, 0)
	insertBooking(t, database, "run-booking", "")
	insertBooking(t, database, "other-run-booking", "")

	// Logs intentionally have no identity, credential or payment columns.
	logs := tableColumns(t, database, "booking_logs")
	if want := []string{"id", "booking_id", "event_id", "phase", "step", "outcome", "duration_ms", "created_at"}; !slices.Equal(logs, want) {
		t.Fatalf("booking_logs columns = %v, want %v", logs, want)
	}
	results := tableColumns(t, database, "booking_results")
	if want := []string{"booking_id", "redirect_url", "permit_pdf_url", "amount_paise", "created_at"}; !slices.Equal(results, want) {
		t.Fatalf("booking_results columns = %v, want %v", results, want)
	}

	mustExec(t, database, `INSERT INTO booking_results (booking_id, redirect_url, permit_pdf_url, amount_paise)
		VALUES ('run-booking', 'https://provider.example/1', 'https://provider.example/1.pdf', 0)`)
	execFails(t, database, `INSERT INTO booking_results (booking_id, redirect_url, permit_pdf_url, amount_paise)
		VALUES ('run-booking', 'https://provider.example/2', 'https://provider.example/2.pdf', 0)`)
	execFails(t, database, `INSERT INTO booking_results (booking_id, redirect_url, permit_pdf_url, amount_paise)
		VALUES ('other-run-booking', 'https://provider.example/3', 'https://provider.example/3.pdf', -1)`)

	for _, id := range []string{"event-1", "event-2"} {
		mustExec(t, database, `INSERT INTO booking_logs (booking_id, event_id, phase, step, outcome, duration_ms)
			VALUES ('run-booking', $1, 'open', 'open-site', 'opened', 0)`, id)
	}
	execFails(t, database, `INSERT INTO booking_logs (booking_id, event_id, phase, step, outcome, duration_ms)
		VALUES ('run-booking', 'event-1', 'open', 'open-site', 'opened', 0)`)
	execFails(t, database, `INSERT INTO booking_logs (booking_id, event_id, phase, step, outcome, duration_ms)
		VALUES ('run-booking', 'event-3', 'open', 'open-site', 'opened', -1)`)

	var indexed int
	if err := database.QueryRow(`SELECT COUNT(*) FROM pg_indexes
		WHERE tablename = 'booking_logs' AND indexname = 'idx_booking_logs_booking_id_id'`).Scan(&indexed); err != nil {
		t.Fatalf("query log index: %v", err)
	}
	if indexed != 1 {
		t.Fatal("booking log pagination index is missing")
	}

	mustExec(t, database, `DELETE FROM bookings WHERE id = 'run-booking'`)
	for _, table := range []string{"booking_results", "booking_logs"} {
		var count int
		if err := database.QueryRow(`SELECT COUNT(*) FROM ` + table + ` WHERE booking_id = 'run-booking'`).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if count != 0 {
			t.Fatalf("%s rows after cascade = %d", table, count)
		}
	}
}

func TestBookingRunRecordsMigrationRollback(t *testing.T) {
	database := openMigratedDatabase(t, 8)
	insertBooking(t, database, "rollback-booking", "")
	mustExec(t, database, `UPDATE bookings SET status = 'PERMIT' WHERE id = 'rollback-booking'`)
	mustExec(t, database, `INSERT INTO booking_results (booking_id, redirect_url, permit_pdf_url, amount_paise)
		VALUES ('rollback-booking', 'https://provider.example/1', 'https://provider.example/1.pdf', 100)`)

	if err := MigrateDown(database); err != nil {
		t.Fatalf("roll back run records migration: %v", err)
	}
	assertTableExists(t, database, "booking_results", false)
	assertTableExists(t, database, "booking_logs", false)
	var status string
	if err := database.QueryRow(`SELECT status FROM bookings WHERE id = 'rollback-booking'`).Scan(&status); err != nil {
		t.Fatalf("booking after rollback: %v", err)
	}
	if status != "CREATED" {
		t.Fatalf("booking status after rollback = %q, want CREATED", status)
	}
}
