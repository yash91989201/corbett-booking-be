package repository

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/model"
)

var (
	ErrBookingRunConflict   = errors.New("booking run payload conflicts with the recorded value")
	ErrBookingInvalidStatus = errors.New("booking status transition is not allowed")
	ErrBookingTestRun       = errors.New("test booking cannot use the real run path")
	ErrBookingRunAttempt    = errors.New("booking run attempt is not current")
	ErrBookingRunNotReady   = errors.New("booking run attempt is not ready")
	ErrBookingStartEarly    = errors.New("booking run cannot start before its scheduled time")
	ErrBookingRunState      = errors.New("booking run operation is not allowed in this state")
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

	// Ready binds one live readiness attempt to the booking revision and
	// assigned agent. An identical retry reuses the attempt.
	Ready(id, agentID, attemptID string, revision int64, now time.Time, grace time.Duration, allowTest bool) (*model.BookingRunAttempt, error)
	ReleaseReadiness(id, agentID, attemptID string, revision int64) error
	// Start claims the scheduled start once. A retry for the same attempt
	// returns the current booking status.
	Start(id, agentID, attemptID string, revision int64, now time.Time, allowTest bool) (*model.BookingRunAttempt, model.BookingStatus, error)
	Progress(id, agentID, attemptID string, revision int64, allowTest bool) error
	Report(id, agentID, attemptID, reportID string, revision int64, outcome model.BookingStatus, result *model.BookingResult, reportHash string, logs []model.BookingRunLog, allowTest bool) (*model.BookingRunAttempt, *model.BookingResult, error)
	// CleanupReadiness expires abandoned readiness and returns those
	// unstarted bookings to CREATED.
	CleanupReadiness(now time.Time) (int, error)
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

	created, err := appendRunLog(tx, log)
	if err != nil {
		return false, err
	}
	return created, tx.Commit()
}

// appendRunLog records one event inside the caller's transaction. A retry of
// the same event key and payload is a no-op; a different payload conflicts.
func appendRunLog(tx *sqlx.Tx, log *model.BookingRunLog) (bool, error) {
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
		return false, nil
	}
	return true, nil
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

const runAttemptColumns = `booking_id, attempt_id, agent_id, config_revision, state,
	ready_expires_at, started_at, report_id, report_hash, reported_status, reported_at,
	created_at, updated_at`

type runBookingRow struct {
	Status         model.BookingStatus `db:"status"`
	Kind           model.BookingKind   `db:"kind"`
	AgentID        *string             `db:"agent_id"`
	ConfigRevision int64               `db:"config_revision"`
	ScheduledAt    time.Time           `db:"scheduled_at"`
}

// lockRunBooking locks the booking row and hides it from anyone but its
// current assignee.
func lockRunBooking(tx *sqlx.Tx, id, agentID string) (*runBookingRow, error) {
	current := &runBookingRow{}
	err := tx.Get(current, `
		SELECT status, kind, agent_id, config_revision, scheduled_at
		FROM bookings WHERE id = $1 FOR UPDATE
	`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrBookingNotFound
	}
	if err != nil {
		return nil, err
	}
	if current.AgentID == nil || *current.AgentID != agentID {
		return nil, ErrBookingNotFound
	}
	return current, nil
}

func readRunAttempt(tx *sqlx.Tx, bookingID, attemptID string) (*model.BookingRunAttempt, error) {
	attempt := &model.BookingRunAttempt{}
	err := tx.Get(attempt, `SELECT `+runAttemptColumns+`
		FROM booking_run_attempts WHERE booking_id = $1 AND attempt_id = $2 FOR UPDATE
	`, bookingID, attemptID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrBookingRunAttempt
	}
	if err != nil {
		return nil, err
	}
	return attempt, nil
}

// expireBookingReadiness invalidates this booking's expired attempts and
// resets an unstarted READY booking to CREATED.
func expireBookingReadiness(tx *sqlx.Tx, bookingID string, now time.Time) (bool, error) {
	if _, err := tx.Exec(`
		UPDATE booking_run_attempts
		SET state = 'EXPIRED', ready_expires_at = NULL, updated_at = $2
		WHERE booking_id = $1 AND state = 'READY' AND ready_expires_at <= $2
	`, bookingID, now); err != nil {
		return false, err
	}
	result, err := tx.Exec(`
		UPDATE bookings SET status = 'CREATED', updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND status = 'READY'
			AND NOT EXISTS (
				SELECT 1 FROM booking_run_attempts
				WHERE booking_id = $1 AND state = 'READY'
			)
	`, bookingID)
	if err != nil {
		return false, err
	}
	changed, err := result.RowsAffected()
	return changed > 0, err
}

func runReadinessExpiry(current *runBookingRow, now time.Time, grace time.Duration) time.Time {
	expiresAt := now.Add(grace)
	if current.ScheduledAt.After(now) {
		expiresAt = current.ScheduledAt.Add(grace)
	}
	return expiresAt
}

func (r *bookingRunRepository) Ready(id, agentID, attemptID string, revision int64, now time.Time, grace time.Duration, allowTest bool) (*model.BookingRunAttempt, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := lockRunBooking(tx, id, agentID)
	if err != nil {
		return nil, err
	}
	if current.ConfigRevision != revision {
		return nil, ErrBookingRevisionStale
	}
	if current.Kind == model.BookingKindTest && !allowTest {
		return nil, ErrBookingTestRun
	}
	reset, err := expireBookingReadiness(tx, id, now)
	if err != nil {
		return nil, err
	}
	if reset {
		current.Status = model.BookingStatusCreated
	}
	if current.Status != model.BookingStatusCreated && current.Status != model.BookingStatusReady {
		return nil, ErrBookingRunState
	}

	live := &model.BookingRunAttempt{}
	err = tx.Get(live, `SELECT `+runAttemptColumns+`
		FROM booking_run_attempts
		WHERE booking_id = $1 AND state = 'READY'
		FOR UPDATE
	`, id)
	if err == nil {
		if live.AttemptID != attemptID || live.ConfigRevision != revision || live.AgentID != agentID {
			return nil, ErrBookingRunAttempt
		}
		expiresAt := runReadinessExpiry(current, now, grace)
		if err := tx.Get(live, `UPDATE booking_run_attempts
			SET ready_expires_at = $3, updated_at = $4
			WHERE booking_id = $1 AND attempt_id = $2 AND state = 'READY'
			RETURNING `+runAttemptColumns, id, attemptID, expiresAt, now); err != nil {
			return nil, err
		}
		return live, tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	expiresAt := runReadinessExpiry(current, now, grace)
	attempt := &model.BookingRunAttempt{}
	err = tx.Get(attempt, `
		INSERT INTO booking_run_attempts (
			booking_id, attempt_id, agent_id, config_revision, state, ready_expires_at
		) VALUES ($1, $2, $3, $4, 'READY', $5)
		ON CONFLICT (booking_id, attempt_id) DO NOTHING
		RETURNING `+runAttemptColumns, id, attemptID, agentID, revision, expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		// The attempt was released or expired earlier; a stale identity
		// cannot prepare the run again.
		return nil, ErrBookingRunAttempt
	}
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`
		UPDATE bookings SET status = 'READY', updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, id); err != nil {
		return nil, err
	}
	return attempt, tx.Commit()
}

func (r *bookingRunRepository) ReleaseReadiness(id, agentID, attemptID string, revision int64) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := lockRunBooking(tx, id, agentID)
	if err != nil {
		return err
	}
	if current.ConfigRevision != revision {
		return ErrBookingRevisionStale
	}
	if current.Status != model.BookingStatusCreated && current.Status != model.BookingStatusReady {
		return ErrBookingRunState
	}
	attempt, err := readRunAttempt(tx, id, attemptID)
	if err != nil {
		return err
	}
	if attempt.ConfigRevision != revision {
		return ErrBookingRunAttempt
	}
	switch attempt.State {
	case model.RunAttemptReady:
		if _, err := tx.Exec(`
			UPDATE booking_run_attempts
			SET state = 'RELEASED', ready_expires_at = NULL, updated_at = CURRENT_TIMESTAMP
			WHERE booking_id = $1 AND attempt_id = $2
		`, id, attemptID); err != nil {
			return err
		}
		if _, err := tx.Exec(`
			UPDATE bookings SET status = 'CREATED', updated_at = CURRENT_TIMESTAMP
			WHERE id = $1 AND status = 'READY'
		`, id); err != nil {
			return err
		}
	case model.RunAttemptExpired, model.RunAttemptReleased:
		// The app withdrew it or it already expired before starting.
	default:
		return ErrBookingRunAttempt
	}
	return tx.Commit()
}

func (r *bookingRunRepository) Start(id, agentID, attemptID string, revision int64, now time.Time, allowTest bool) (*model.BookingRunAttempt, model.BookingStatus, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := lockRunBooking(tx, id, agentID)
	if err != nil {
		return nil, "", err
	}
	if current.ConfigRevision != revision {
		return nil, "", ErrBookingRevisionStale
	}
	if current.Kind == model.BookingKindTest && !allowTest {
		return nil, "", ErrBookingTestRun
	}
	reset, err := expireBookingReadiness(tx, id, now)
	if err != nil {
		return nil, "", err
	}
	if reset {
		current.Status = model.BookingStatusCreated
	}
	attempt, err := readRunAttempt(tx, id, attemptID)
	if err != nil {
		return nil, "", err
	}
	if attempt.ConfigRevision != revision {
		return nil, "", ErrBookingRunAttempt
	}
	switch attempt.State {
	case model.RunAttemptStarted, model.RunAttemptReported:
		// The claim was accepted before; resolve the retry to the current
		// status instead of claiming again.
		return attempt, current.Status, tx.Commit()
	case model.RunAttemptReady:
	default:
		return nil, "", ErrBookingRunAttempt
	}
	if current.Status != model.BookingStatusReady {
		return nil, "", ErrBookingRunNotReady
	}
	if now.Before(current.ScheduledAt) {
		return nil, "", ErrBookingStartEarly
	}
	if err := tx.Get(attempt, `
		UPDATE booking_run_attempts
		SET state = 'STARTED', started_at = $3, ready_expires_at = NULL, updated_at = $3
		WHERE booking_id = $1 AND attempt_id = $2 AND state = 'READY'
		RETURNING `+runAttemptColumns, id, attemptID, now); err != nil {
		return nil, "", err
	}
	if _, err := tx.Exec(`
		UPDATE bookings SET status = 'STARTED', updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND status = 'READY'
	`, id); err != nil {
		return nil, "", err
	}
	return attempt, model.BookingStatusStarted, tx.Commit()
}

func (r *bookingRunRepository) Progress(id, agentID, attemptID string, revision int64, allowTest bool) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := lockRunBooking(tx, id, agentID)
	if err != nil {
		return err
	}
	if current.ConfigRevision != revision {
		return ErrBookingRevisionStale
	}
	if current.Kind == model.BookingKindTest && !allowTest {
		return ErrBookingTestRun
	}
	attempt, err := readRunAttempt(tx, id, attemptID)
	if err != nil {
		return err
	}
	if attempt.ConfigRevision != revision || attempt.State != model.RunAttemptStarted {
		return ErrBookingRunAttempt
	}
	switch current.Status {
	case model.BookingStatusBooking:
		return tx.Commit()
	case model.BookingStatusStarted:
		if _, err := tx.Exec(`
			UPDATE bookings SET status = 'BOOKING', updated_at = CURRENT_TIMESTAMP
			WHERE id = $1 AND status = 'STARTED'
		`, id); err != nil {
			return err
		}
		return tx.Commit()
	default:
		return ErrBookingRunState
	}
}

func (r *bookingRunRepository) Report(id, agentID, attemptID, reportID string, revision int64, outcome model.BookingStatus, result *model.BookingResult, reportHash string, logs []model.BookingRunLog, allowTest bool) (*model.BookingRunAttempt, *model.BookingResult, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := lockRunBooking(tx, id, agentID)
	if err != nil {
		return nil, nil, err
	}
	if current.ConfigRevision != revision {
		return nil, nil, ErrBookingRevisionStale
	}
	if current.Kind == model.BookingKindTest && !allowTest {
		return nil, nil, ErrBookingTestRun
	}
	attempt, err := readRunAttempt(tx, id, attemptID)
	if err != nil {
		return nil, nil, err
	}
	if attempt.ConfigRevision != revision {
		return nil, nil, ErrBookingRunAttempt
	}
	if attempt.State == model.RunAttemptReported {
		if attempt.ReportID == nil || *attempt.ReportID != reportID ||
			attempt.ReportHash == nil || *attempt.ReportHash != reportHash {
			return nil, nil, ErrBookingRunConflict
		}
		stored, err := readRunResult(tx, id, attempt)
		if err != nil {
			return nil, nil, err
		}
		return attempt, stored, tx.Commit()
	}
	if attempt.State != model.RunAttemptStarted {
		return nil, nil, ErrBookingRunAttempt
	}

	switch outcome {
	case model.BookingStatusPermit:
		if current.Kind != model.BookingKindReal || result == nil {
			return nil, nil, ErrBookingTestRun
		}
		if current.Status != model.BookingStatusBooking {
			return nil, nil, ErrBookingRunState
		}
	case model.BookingStatusTestCompleted:
		if current.Kind != model.BookingKindTest || !allowTest {
			return nil, nil, ErrBookingTestRun
		}
		if current.Status != model.BookingStatusBooking {
			return nil, nil, ErrBookingRunState
		}
	case model.BookingStatusFailed:
		if current.Status != model.BookingStatusStarted && current.Status != model.BookingStatusBooking {
			return nil, nil, ErrBookingRunState
		}
	default:
		return nil, nil, ErrBookingInvalidStatus
	}

	if outcome == model.BookingStatusPermit {
		if _, err := tx.Exec(`
			INSERT INTO booking_results (booking_id, redirect_url, permit_pdf_url, amount_paise)
			VALUES ($1, $2, $3, $4)
		`, id, result.RedirectURL, result.PermitPDFURL, result.AmountPaise); err != nil {
			return nil, nil, err
		}
	}
	for i := range logs {
		logs[i].BookingID = id
		if _, err := appendRunLog(tx, &logs[i]); err != nil {
			return nil, nil, err
		}
	}
	reportedAt := time.Now().UTC()
	if err := tx.Get(attempt, `
		UPDATE booking_run_attempts
		SET state = 'REPORTED', report_id = $3, report_hash = $4,
			reported_status = $5, reported_at = $6, updated_at = $6
		WHERE booking_id = $1 AND attempt_id = $2 AND state = 'STARTED'
		RETURNING `+runAttemptColumns, id, attemptID, reportID, reportHash, outcome, reportedAt); err != nil {
		return nil, nil, err
	}
	if _, err := tx.Exec(`
		UPDATE bookings SET status = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, id, outcome); err != nil {
		return nil, nil, err
	}
	stored, err := readRunResult(tx, id, attempt)
	if err != nil {
		return nil, nil, err
	}
	return attempt, stored, tx.Commit()
}

func readRunResult(tx *sqlx.Tx, id string, attempt *model.BookingRunAttempt) (*model.BookingResult, error) {
	if attempt.ReportedStatus == nil || *attempt.ReportedStatus != model.BookingStatusPermit {
		return nil, nil
	}
	result := &model.BookingResult{}
	err := tx.Get(result, `SELECT redirect_url, permit_pdf_url, amount_paise, created_at
		FROM booking_results WHERE booking_id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("booking is PERMIT without a result")
	}
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *bookingRunRepository) CleanupReadiness(now time.Time) (int, error) {
	tx, err := r.db.Beginx()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	// Lock the booking rows before their attempt rows, matching every agent
	// run write, so cleanup cannot deadlock with a concurrent readiness.
	result, err := tx.Exec(`
		UPDATE bookings SET status = 'CREATED', updated_at = CURRENT_TIMESTAMP
		WHERE status = 'READY'
			AND EXISTS (
				SELECT 1 FROM booking_run_attempts
				WHERE booking_id = bookings.id AND state = 'READY'
					AND ready_expires_at <= $1
			)
	`, now)
	if err != nil {
		return 0, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(`
		UPDATE booking_run_attempts
		SET state = 'EXPIRED', ready_expires_at = NULL, updated_at = $1
		WHERE state = 'READY' AND ready_expires_at <= $1
	`, now); err != nil {
		return 0, err
	}
	return int(changed), tx.Commit()
}

// canTransition is the internal lifecycle graph. PERMIT is reached only
// through Complete, which writes the result in the same transaction.
func canTransition(from, to model.BookingStatus) bool {
	switch from {
	case model.BookingStatusCreated:
		return to == model.BookingStatusStarted
	case model.BookingStatusReady:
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
