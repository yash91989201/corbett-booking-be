package repository_test

import (
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/testutil"
)

func countBookingChangeEvents(t *testing.T, database *sqlx.DB) int {
	t.Helper()
	var count int
	if err := database.Get(&count, `SELECT COUNT(*) FROM booking_change_events`); err != nil {
		t.Fatalf("count change events: %v", err)
	}
	return count
}

func TestBookingChangePruneRemovesOnlyExpiredHistory(t *testing.T) {
	database := testutil.NewDatabase(t)
	for _, statement := range []string{
		`INSERT INTO bookings (id, name, agent_id, created_by_admin_id, status, scheduled_at, settings, config_revision)
			VALUES ('retain-booking', 'Trip', NULL, 'retain-admin', 'CREATED', now(), '{}', 1)`,
		`INSERT INTO booking_details (booking_id, check_in, check_out, room_count, stay_name, room_name)
			VALUES ('retain-booking', '2030-01-02', '2030-01-03', 1, 'Stay', 'Room')`,
		`INSERT INTO booking_passengers (id, booking_id, position, name, gender, age, pax_category, tourist_type, nationality, id_type)
			VALUES ('retain-passenger', 'retain-booking', 1, 'Person', 'MALE', 30, 'indian', 'INDIA_SAARC_OCI', 'India', 'AADHAAR')`,
		`INSERT INTO booking_documents (id, passenger_id, side, media_type, size, state)
			VALUES ('retain-doc', 'retain-passenger', 'FRONT', 'image/png', 64, 'ATTACHED')`,
		`INSERT INTO booking_change_events (booking_id, actor_id, actor_role, occurred_at, changes)
			VALUES ('retain-booking', 'old-admin', 'admin', now() - interval '181 days', '[{"field":"name","operation":"update"}]')`,
		`INSERT INTO booking_change_events (booking_id, actor_id, actor_role, occurred_at, changes)
			VALUES ('retain-booking', 'recent-admin', 'admin', now() - interval '179 days', '[{"field":"name","operation":"update"}]')`,
	} {
		if _, err := database.Exec(statement); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	changes := repository.NewBookingChangeRepository(database)
	removed, err := changes.Prune(time.Now().Add(-model.AdminAuditRetention), 100)
	if err != nil {
		t.Fatalf("Prune() error = %v", err)
	}
	if removed != 1 {
		t.Fatalf("pruned = %d, want 1", removed)
	}

	var actors []string
	if err := database.Select(&actors, `SELECT actor_id FROM booking_change_events ORDER BY id`); err != nil {
		t.Fatalf("read events: %v", err)
	}
	if len(actors) != 1 || actors[0] != "recent-admin" {
		t.Fatalf("remaining actors = %v, want [recent-admin]", actors)
	}
	for table, want := range map[string]int{
		"bookings": 1, "booking_passengers": 1, "booking_documents": 1,
	} {
		var count int
		if err := database.Get(&count, `SELECT COUNT(*) FROM `+table); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if count != want {
			t.Fatalf("%s rows = %d, want %d", table, count, want)
		}
	}
}

func TestBookingChangeReconcilesFeedbackClearUnderLock(t *testing.T) {
	database := testutil.NewDatabase(t)
	admin, agent, other := seedBookingAccounts(t, database)
	bookings := repository.NewBookingRepository(database)
	changes := repository.NewBookingChangeRepository(database)
	scheduled := time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC)
	actor := model.ChangeActor{ID: admin.ID, Role: model.RoleAdmin}

	t.Run("stale clear marker is dropped", func(t *testing.T) {
		mustCreateBooking(t, bookings, "stale-clear", &agent.ID, admin.ID, scheduled)
		if _, _, _, err := bookings.Update("stale-clear", repository.BookingPatch{
			ExpectedRevision: 1, AgentID: &other.ID, Actor: actor,
			Changes: []model.BookingChange{
				{Field: "agent_id", Operation: "update"},
				{Field: "agent_feedback", Operation: "clear"},
			},
		}); err != nil {
			t.Fatalf("Update() error = %v", err)
		}
		events, _, err := changes.List("stale-clear", 0, 10)
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if len(events) != 1 || len(events[0].Changes) != 1 || events[0].Changes[0].Field != "agent_id" {
			t.Fatalf("events = %+v, want only agent_id", events)
		}
	})

	t.Run("missing clear marker is added", func(t *testing.T) {
		mustCreateBooking(t, bookings, "locked-clear", &agent.ID, admin.ID, scheduled)
		feedback := "keep me"
		if err := bookings.SetFeedback("locked-clear", agent.ID, &feedback); err != nil {
			t.Fatalf("SetFeedback() error = %v", err)
		}
		if _, _, _, err := bookings.Update("locked-clear", repository.BookingPatch{
			ExpectedRevision: 1, AgentID: &other.ID, Actor: actor,
			Changes: []model.BookingChange{{Field: "agent_id", Operation: "update"}},
		}); err != nil {
			t.Fatalf("Update() error = %v", err)
		}
		events, _, err := changes.List("locked-clear", 0, 10)
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if len(events) != 2 {
			t.Fatalf("events = %+v, want feedback and reassignment", events)
		}
		var cleared bool
		for _, change := range events[0].Changes {
			if change.Field == "agent_feedback" && change.Operation == "clear" {
				cleared = true
			}
		}
		if !cleared {
			t.Fatalf("reassignment changes = %+v, want agent_feedback clear", events[0].Changes)
		}
	})
}
