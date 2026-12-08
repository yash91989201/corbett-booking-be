package repository

import (
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
)

// BookingChangeRepository owns redacted edit-history reads and retention.
type BookingChangeRepository interface {
	List(bookingID string, beforeID int64, limit int) ([]model.BookingChangeEvent, bool, error)
	Prune(before time.Time, limit int) (int64, error)
}

type bookingChangeRepository struct {
	db *sqlx.DB
}

func NewBookingChangeRepository(db *sqlx.DB) BookingChangeRepository {
	return &bookingChangeRepository{db: db}
}

func (r *bookingChangeRepository) List(bookingID string, beforeID int64, limit int) ([]model.BookingChangeEvent, bool, error) {
	if limit <= 0 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	query := `SELECT id, booking_id, actor_id, actor_role, occurred_at, changes
		FROM booking_change_events WHERE booking_id = $1`
	args := []any{bookingID}
	if beforeID > 0 {
		args = append(args, beforeID)
		query += ` AND id < $` + strconv.Itoa(len(args))
	}
	args = append(args, limit+1)
	query += ` ORDER BY id DESC LIMIT $` + strconv.Itoa(len(args))

	events := []model.BookingChangeEvent{}
	if err := r.db.Select(&events, query, args...); err != nil {
		return nil, false, err
	}
	more := len(events) > limit
	if more {
		events = events[:limit]
	}
	return events, more, nil
}

func (r *bookingChangeRepository) Prune(before time.Time, limit int) (int64, error) {
	if limit <= 0 {
		limit = 1000
	}
	result, err := r.db.Exec(`
		DELETE FROM booking_change_events WHERE id IN (
			SELECT id FROM booking_change_events WHERE occurred_at < $1 ORDER BY id LIMIT $2
		)
	`, before, limit)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// insertChangeEvent appends one staff edit inside the caller's transaction.
func insertChangeEvent(tx *sqlx.Tx, event *model.BookingChangeEvent) error {
	if len(event.Changes) == 0 {
		return nil
	}
	_, err := tx.Exec(`
		INSERT INTO booking_change_events (booking_id, actor_id, actor_role, occurred_at, changes)
		VALUES ($1, $2, $3, $4, $5)
	`, event.BookingID, event.ActorID, event.ActorRole, event.OccurredAt, event.Changes)
	return err
}
