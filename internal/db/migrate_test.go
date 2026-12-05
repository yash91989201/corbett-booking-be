package db

import (
	"database/sql"
	"testing"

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
		"users": true, "tokens": true, "sessions": true,
		"subscriptions": true, "admin_audit_events": true,
		"profiles": false,
		"files":    true, "newsletter_subscribers": false,
		"workspaces": true, "workspace_members": true, "workspace_invitations": true, "workspace_audit_events": true,
		"goals": false, "goal_entries": false,
	}
	for table, want := range expected {
		assertTableExists(t, database, table, want)
	}

	for _, column := range []string{"provider_subscription_created_at", "provider_state_updated_at", "provider_payment_updated_at"} {
		assertColumnExists(t, database, "subscriptions", column)
	}
	for _, column := range []string{"checkout_attempt_id", "checkout_provider", "checkout_plan_id", "checkout_interval", "checkout_url", "checkout_expires_at", "checkout_pending_until"} {
		assertColumnExists(t, database, "subscriptions", column)
	}
	assertColumnExists(t, database, "subscriptions", "workspace_id")
	assertColumnMissing(t, database, "subscriptions", "user_id")
	assertColumnExists(t, database, "sessions", "impersonator_user_id")
	assertColumnExists(t, database, "users", "name")
	assertColumnExists(t, database, "users", "updated_at")
	assertColumnExists(t, database, "tokens", "token_hash")
	assertColumnMissing(t, database, "tokens", "token")
	assertColumnMissing(t, database, "tokens", "used_at")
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
