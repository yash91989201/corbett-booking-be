package model

import "time"

// BookingResult is the approved provider outcome stored with a PERMIT run.
// Both links are absolute HTTPS URLs; the backend never fetches them.
type BookingResult struct {
	RedirectURL  string    `db:"redirect_url" json:"redirect_url"`
	PermitPDFURL string    `db:"permit_pdf_url" json:"permit_pdf_url"`
	AmountPaise  int64     `db:"amount_paise" json:"amount_paise"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

// BookingRunLog is one append-only automation step. It carries no identity,
// credential or payment data by construction.
type BookingRunLog struct {
	ID         int64     `db:"id" json:"id"`
	BookingID  string    `db:"booking_id" json:"-"`
	EventID    string    `db:"event_id" json:"event_id"`
	Phase      string    `db:"phase" json:"phase"`
	Step       string    `db:"step" json:"step"`
	Outcome    string    `db:"outcome" json:"outcome"`
	DurationMS int64     `db:"duration_ms" json:"duration_ms"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
}

// BookingRunAttemptState tracks one agent run preparation. READY is the only
// live readiness state; a start or a terminal report leaves it.
type BookingRunAttemptState string

const (
	RunAttemptReady    BookingRunAttemptState = "READY"
	RunAttemptStarted  BookingRunAttemptState = "STARTED"
	RunAttemptReported BookingRunAttemptState = "REPORTED"
	RunAttemptExpired  BookingRunAttemptState = "EXPIRED"
	RunAttemptReleased BookingRunAttemptState = "RELEASED"
)

// BookingRunAttempt is one client-generated run identity. It binds readiness
// to the booking revision and assigned agent, and records the accepted report
// so a retry resolves to the same outcome.
type BookingRunAttempt struct {
	BookingID      string                 `db:"booking_id"`
	AttemptID      string                 `db:"attempt_id"`
	AgentID        string                 `db:"agent_id"`
	ConfigRevision int64                  `db:"config_revision"`
	State          BookingRunAttemptState `db:"state"`
	ReadyExpiresAt *time.Time             `db:"ready_expires_at"`
	StartedAt      *time.Time             `db:"started_at"`
	ReportID       *string                `db:"report_id"`
	ReportHash     *string                `db:"report_hash"`
	ReportedStatus *BookingStatus         `db:"reported_status"`
	ReportedAt     *time.Time             `db:"reported_at"`
	CreatedAt      time.Time              `db:"created_at"`
	UpdatedAt      time.Time              `db:"updated_at"`
}
