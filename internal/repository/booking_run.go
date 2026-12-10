package repository

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
)

var (
	ErrBookingRunConflict   = errors.New("booking run payload conflicts with the recorded value")
	ErrBookingInvalidStatus = errors.New("booking status transition is not allowed")
	ErrBookingTestRun       = errors.New("test booking cannot use the real run path")
)

// BookingRunRepository owns internal lifecycle transitions, results and
// append-only step logs. None of it is writable through the staff API.
type BookingRunRepository interface {
	Transition(id string, next model.BookingStatus, allowTest bool) error
	Complete(id string, result model.BookingResult) error
	CompleteTest(id string) error
	// AppendLog returns false when the event was already recorded with the
	// same payload, and ErrBookingRunConflict when it was recorded with a
	// different one.
	AppendLog(log *model.BookingRunLog) (bool, error)
	ListLogs(bookingID string, afterID int64, limit int) ([]model.BookingRunLog, bool, error)
}

type bookingRunRepository struct {
	db *sqlx.DB
}

func NewBookingRunRepository(db *sqlx.DB) BookingRunRepository {
	return &bookingRunRepository{db: db}
}

func (r *bookingRunRepository) Transition(id string, next model.BookingStatus, allowTest bool) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	current := struct {
		Status  model.BookingStatus `db:"status"`
		Kind    model.BookingKind   `db:"kind"`
		AgentID *string             `db:"agent_id"`
	}{}
	err = tx.Get(&current, `SELECT status, kind, agent_id FROM bookings WHERE id = $1 FOR UPDATE`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrBookingNotFound
	}
	if err != nil {
		return err
	}
	if current.Kind == model.BookingKindTest && !allowTest {
		return ErrBookingTestRun
	}
	// A producer retry repeats the same transition; treat it as success.
	if current.Status == next {
		return tx.Commit()
	}
	if !canTransition(current.Status, next) {
		return ErrBookingInvalidStatus
	}
	if next == model.BookingStatusStarted && current.AgentID == nil {
		return ErrBookingInvalidStatus
	}
	if _, err := tx.Exec(`UPDATE bookings SET status = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1`, id, next); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *bookingRunRepository) Complete(id string, result model.BookingResult) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	current := struct {
		Status model.BookingStatus `db:"status"`
		Kind   model.BookingKind   `db:"kind"`
	}{}
	err = tx.Get(&current, `SELECT status, kind FROM bookings WHERE id = $1 FOR UPDATE`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrBookingNotFound
	}
	if err != nil {
		return err
	}
	if current.Kind == model.BookingKindTest {
		return ErrBookingTestRun
	}
	status := current.Status
	if status == model.BookingStatusPermit {
		existing := model.BookingResult{}
		err = tx.Get(&existing, `SELECT redirect_url, permit_pdf_url, amount_paise, created_at
			FROM booking_results WHERE booking_id = $1`, id)
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("booking is PERMIT without a result")
		}
		if err != nil {
			return err
		}
		if !sameResult(existing, result) {
			return ErrBookingRunConflict
		}
		return tx.Commit()
	}
	if status != model.BookingStatusBooking {
		return ErrBookingInvalidStatus
	}
	if _, err := tx.Exec(`
		INSERT INTO booking_results (booking_id, redirect_url, permit_pdf_url, amount_paise)
		VALUES ($1, $2, $3, $4)
	`, id, result.RedirectURL, result.PermitPDFURL, result.AmountPaise); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE bookings SET status = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1`, id, model.BookingStatusPermit); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *bookingRunRepository) CompleteTest(id string) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	current := struct {
		Status model.BookingStatus `db:"status"`
		Kind   model.BookingKind   `db:"kind"`
	}{}
	err = tx.Get(&current, `SELECT status, kind FROM bookings WHERE id = $1 FOR UPDATE`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrBookingNotFound
	}
	if err != nil {
		return err
	}
	if current.Kind != model.BookingKindTest {
		return ErrBookingTestRun
	}
	if current.Status == model.BookingStatusTestCompleted {
		return tx.Commit()
	}
	if current.Status != model.BookingStatusBooking {
		return ErrBookingInvalidStatus
	}
	if _, err := tx.Exec(`
		UPDATE bookings SET status = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1
	`, id, model.BookingStatusTestCompleted); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *bookingRunRepository) AppendLog(log *model.BookingRunLog) (bool, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.Exec(`
		INSERT INTO booking_logs (booking_id, event_id, phase, step, outcome, duration_ms)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (booking_id, event_id) DO NOTHING
	`, log.BookingID, log.EventID, log.Phase, log.Step, log.Outcome, log.DurationMS)
	if err != nil {
		if isForeignKeyViolation(err) {
			return false, ErrBookingNotFound
		}
		return false, err
	}
	created, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if created == 0 {
		existing := model.BookingRunLog{}
		err = tx.Get(&existing, `SELECT id, booking_id, event_id, phase, step, outcome, duration_ms, created_at
			FROM booking_logs WHERE booking_id = $1 AND event_id = $2`, log.BookingID, log.EventID)
		if errors.Is(err, sql.ErrNoRows) {
			// The booking was deleted between the insert and this read; its
			// log went with it.
			return false, ErrBookingNotFound
		}
		if err != nil {
			return false, err
		}
		if existing.Phase != log.Phase || existing.Step != log.Step ||
			existing.Outcome != log.Outcome || existing.DurationMS != log.DurationMS {
			return false, ErrBookingRunConflict
		}
		return false, tx.Commit()
	}
	return true, tx.Commit()
}

func (r *bookingRunRepository) ListLogs(bookingID string, afterID int64, limit int) ([]model.BookingRunLog, bool, error) {
	if limit <= 0 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	query := `SELECT id, booking_id, event_id, phase, step, outcome, duration_ms, created_at
		FROM booking_logs WHERE booking_id = $1`
	args := []any{bookingID}
	if afterID > 0 {
		args = append(args, afterID)
		query += ` AND id > $` + strconv.Itoa(len(args))
	}
	args = append(args, limit+1)
	query += ` ORDER BY id LIMIT $` + strconv.Itoa(len(args))

	logs := []model.BookingRunLog{}
	if err := r.db.Select(&logs, query, args...); err != nil {
		return nil, false, err
	}
	more := len(logs) > limit
	if more {
		logs = logs[:limit]
	}
	return logs, more, nil
}

// canTransition is the internal lifecycle graph. PERMIT is reached only
// through Complete, which writes the result in the same transaction.
func canTransition(from, to model.BookingStatus) bool {
	switch from {
	case model.BookingStatusCreated:
		return to == model.BookingStatusStarted
	case model.BookingStatusStarted:
		return to == model.BookingStatusBooking || to == model.BookingStatusFailed
	case model.BookingStatusBooking:
		return to == model.BookingStatusFailed
	}
	return false
}

func sameResult(a, b model.BookingResult) bool {
	return a.RedirectURL == b.RedirectURL &&
		a.PermitPDFURL == b.PermitPDFURL &&
		a.AmountPaise == b.AmountPaise
}

func isForeignKeyViolation(err error) bool {
	message := err.Error()
	return strings.Contains(message, "foreign key constraint") || strings.Contains(message, "FOREIGN KEY constraint failed")
}
