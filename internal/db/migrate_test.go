package db

import (
	"database/sql"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/yash91989201/corbett-booking-be/internal/testpostgres"
)

func TestMigrationsCreateSelectedSchema(t *testing.T) {
	var database *sql.DB
	var err error
	configured, err := Init(testpostgres.DatabaseURL(t))
	if err == nil {
		database = configured.DB
	}
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	if err := RunMigrations(database); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	expected := map[string]bool{
		"users": true, "tokens": false, "sessions": true,
		"subscriptions": false, "admin_audit_events": true,
		"profiles": false,
		"files":    true, "newsletter_subscribers": false,
		"workspaces": false, "workspace_members": false, "workspace_invitations": false, "workspace_audit_events": false, "api_tokens": false,
		"goals": false, "goal_entries": false,
		"bookings": true, "booking_details": true, "booking_passengers": true,
		"booking_change_events": true,
	}
	for table, want := range expected {
		assertTableExists(t, database, table, want)
	}

	assertColumnExists(t, database, "sessions", "purpose")
	assertColumnExists(t, database, "users", "role")
	assertColumnExists(t, database, "users", "whatsapp_number")
	assertColumnExists(t, database, "users", "temporary_password_expires_at")
	assertColumnExists(t, database, "users", "name")
	assertColumnExists(t, database, "users", "updated_at")
	assertColumnMissing(t, database, "sessions", "impersonator_user_id")
	assertColumnMissing(t, database, "users", "pending_email")
	assertColumnMissing(t, database, "admin_audit_events", "workspace_id")
}

func assertColumnMissing(t *testing.T, database *sql.DB, table, column string) {
	t.Helper()
	exists, err := columnExists(database, table, column)
	if err != nil {
		t.Fatalf("query columns for %s: %v", table, err)
	}
	if exists {
		t.Fatalf("column %s.%s exists", table, column)
	}
}

func assertColumnExists(t *testing.T, database *sql.DB, table, column string) {
	t.Helper()
	exists, err := columnExists(database, table, column)
	if err != nil {
		t.Fatalf("query columns for %s: %v", table, err)
	}
	if !exists {
		t.Fatalf("column %s.%s does not exist", table, column)
	}
}

func columnExists(database *sql.DB, table, column string) (bool, error) {
	var count int
	err := database.QueryRow(
		"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = 'public' AND table_name = $1 AND column_name = $2",
		table,
		column,
	).Scan(&count)
	return count == 1, err
}

func assertTableExists(t *testing.T, database *sql.DB, table string, want bool) {
	t.Helper()
	var count int
	if err := database.QueryRow(
		"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name = $1",
		table,
	).Scan(&count); err != nil {
		t.Fatalf("query table %s: %v", table, err)
	}
	if got := count == 1; got != want {
		t.Fatalf("table %s exists = %t, want %t", table, got, want)
	}
}

func TestStaffMigrationRollbackKeepsExistingAccounts(t *testing.T) {
	configured, err := Init(testpostgres.DatabaseURL(t))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer configured.DB.Close()
	if err := RunMigrations(configured.DB); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	if _, err := configured.DB.Exec(`INSERT INTO users (id, email, name) VALUES ('existing-user', 'existing@example.com', 'Existing')`); err != nil {
		t.Fatalf("insert existing user: %v", err)
	}
	if err := MigrateDown(configured.DB); err != nil {
		t.Fatalf("roll back change history migration: %v", err)
	}
	if err := MigrateDown(configured.DB); err != nil {
		t.Fatalf("roll back documents migration: %v", err)
	}
	if err := MigrateDown(configured.DB); err != nil {
		t.Fatalf("roll back bookings migration: %v", err)
	}
	if err := MigrateDown(configured.DB); err != nil {
		t.Fatalf("roll back workspace migration: %v", err)
	}
	if err := MigrateDown(configured.DB); err != nil {
		t.Fatalf("roll back staff migration: %v", err)
	}
	assertColumnMissing(t, configured.DB, "users", "role")
	assertColumnMissing(t, configured.DB, "sessions", "purpose")
	var email string
	if err := configured.DB.QueryRow(`SELECT email FROM users WHERE id = 'existing-user'`).Scan(&email); err != nil {
		t.Fatalf("existing user after rollback: %v", err)
	}
	if email != "existing@example.com" {
		t.Fatalf("existing email = %q", email)
	}
}

func TestWorkspaceRemovalPreservesExistingStaffData(t *testing.T) {
	configured, err := Init(testpostgres.DatabaseURL(t))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer configured.DB.Close()
	if err := setupGoose(); err != nil {
		t.Fatalf("set up goose: %v", err)
	}
	if err := goose.UpTo(configured.DB, ".", 3); err != nil {
		t.Fatalf("migrate to staff schema: %v", err)
	}
	if _, err := configured.DB.Exec(`INSERT INTO users (id, email, name, role) VALUES ('kept-staff', 'kept@example.com', 'Kept', 'agent')`); err != nil {
		t.Fatalf("insert staff user: %v", err)
	}
	if _, err := configured.DB.Exec(`INSERT INTO workspaces (id, name, slug, created_by) VALUES ('old-workspace', 'Old', 'old', 'kept-staff')`); err != nil {
		t.Fatalf("insert workspace: %v", err)
	}
	if _, err := configured.DB.Exec(`INSERT INTO workspace_members (id, workspace_id, user_id, role) VALUES ('old-member', 'old-workspace', 'kept-staff', 'owner')`); err != nil {
		t.Fatalf("insert membership: %v", err)
	}
	if err := RunMigrations(configured.DB); err != nil {
		t.Fatalf("apply workspace removal: %v", err)
	}
	assertTableExists(t, configured.DB, "workspaces", false)
	assertTableExists(t, configured.DB, "workspace_members", false)
	var email string
	if err := configured.DB.QueryRow(`SELECT email FROM users WHERE id = 'kept-staff'`).Scan(&email); err != nil {
		t.Fatalf("staff user after removal: %v", err)
	}
	if email != "kept@example.com" {
		t.Fatalf("staff email = %q", email)
	}
}
