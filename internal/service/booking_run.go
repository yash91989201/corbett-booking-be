package service

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
)

// CompleteRunInput is the approved provider outcome of a successful run.
type CompleteRunInput struct {
	RedirectURL  string `json:"redirect_url"`
	PermitPDFURL string `json:"permit_pdf_url"`
	AmountPaise  int64  `json:"amount_paise"`
}

// RecordRunLogInput is one bounded automation step. It has no field for
// identity, credential or payment data.
type RecordRunLogInput struct {
	EventID    string `json:"event_id"`
	Phase      string `json:"phase"`
	Step       string `json:"step"`
	Outcome    string `json:"outcome"`
	DurationMS int64  `json:"duration_ms"`
}

type BookingLogPage struct {
	Items      []model.BookingRunLog `json:"items"`
	NextCursor *string               `json:"next_cursor"`
}

// runLogSecretPattern catches high-confidence secrets and identity numbers in
// free text. Passenger names cannot be recognized by pattern; the log input
// has no identity fields for them.
var runLogSecretPattern = regexp.MustCompile(`(?i)(token|secret|password|session|authorization|card|cvv)\s*[:=]|bearer\s+\S+|\b\d(?:[ -]?\d){11,18}\b|\b(otp|one[- ]time code)\s*[:=]?\s*\d{4,8}\b`)

const (
	maxRunEventID = 200
	maxRunPhase   = 100
	maxRunStep    = 100
	maxRunOutcome = 1000
)

// TransitionRun records internal automation progress. Staff HTTP routes
// cannot reach it.
func (s *BookingService) TransitionRun(id string, next model.BookingStatus) error {
	if next != model.BookingStatusStarted && next != model.BookingStatusBooking && next != model.BookingStatusFailed {
		return repository.ErrBookingInvalidStatus
	}
	if s.runs == nil {
		return errors.New("booking run records are not configured")
	}
	return s.runs.Transition(id, next, s.testRunsOK)
}

// CompleteRun atomically stores the result and moves BOOKING to PERMIT.
func (s *BookingService) CompleteRun(id string, in CompleteRunInput) error {
	errs := BookingFieldErrors{}
	redirect, e := validateResultURL("redirect_url", in.RedirectURL)
	errs = MergeBookingFieldErrors(errs, e)
	permit, e := validateResultURL("permit_pdf_url", in.PermitPDFURL)
	errs = MergeBookingFieldErrors(errs, e)
	if in.AmountPaise < 0 {
		errs["amount_paise"] = "amount_paise must not be negative"
	}
	if len(errs) > 0 {
		return errs
	}
	if s.runs == nil {
		return errors.New("booking run records are not configured")
	}
	return s.runs.Complete(id, model.BookingResult{
		RedirectURL: redirect, PermitPDFURL: permit, AmountPaise: in.AmountPaise,
	})
}

// CompleteTestRun ends a test booking without payment or a result. It is
// refused until the deployment's automation consumer supports dry runs.
func (s *BookingService) CompleteTestRun(id string) error {
	if !s.testRunsOK {
		return repository.ErrBookingTestRun
	}
	if s.runs == nil {
		return errors.New("booking run records are not configured")
	}
	return s.runs.CompleteTest(id)
}

// RecordRunLog appends one step event; a retry of the same event and payload
// is a no-op.
func (s *BookingService) RecordRunLog(bookingID string, in RecordRunLogInput) error {
	errs := BookingFieldErrors{}
	eventID, e := boundedRunText("event_id", in.EventID, maxRunEventID)
	errs = MergeBookingFieldErrors(errs, e)
	phase, e := boundedRunText("phase", in.Phase, maxRunPhase)
	errs = MergeBookingFieldErrors(errs, e)
	step, e := boundedRunText("step", in.Step, maxRunStep)
	errs = MergeBookingFieldErrors(errs, e)
	outcome, e := boundedRunText("outcome", in.Outcome, maxRunOutcome)
	errs = MergeBookingFieldErrors(errs, e)
	if in.DurationMS < 0 {
		errs["duration_ms"] = "duration_ms must not be negative"
	}
	if len(errs) > 0 {
		return errs
	}
	if s.runs == nil {
		return errors.New("booking run records are not configured")
	}
	_, err := s.runs.AppendLog(&model.BookingRunLog{
		BookingID: bookingID, EventID: eventID, Phase: phase, Step: step,
		Outcome: outcome, DurationMS: in.DurationMS,
	})
	return err
}

// Logs returns the run log page authorized for the admin or assigned agent.
func (s *BookingService) Logs(u *model.User, id, cursor string, limit int) (*BookingLogPage, error) {
	if _, _, _, err := s.load(u, id); err != nil {
		return nil, err
	}
	if s.runs == nil {
		return nil, errors.New("booking run records are not configured")
	}
	var after int64
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil {
			return nil, BookingFieldErrors{"cursor": "invalid cursor"}
		}
		after, err = strconv.ParseInt(string(raw), 10, 64)
		if err != nil || after < 1 {
			return nil, BookingFieldErrors{"cursor": "invalid cursor"}
		}
	}
	if limit == 0 {
		limit = 25
	}
	if limit < 1 || limit > 100 {
		return nil, BookingFieldErrors{"limit": "limit must be between 1 and 100"}
	}
	logs, more, err := s.runs.ListLogs(id, after, limit)
	if err != nil {
		return nil, err
	}
	page := &BookingLogPage{Items: make([]model.BookingRunLog, 0, len(logs))}
	for _, log := range logs {
		log.CreatedAt = log.CreatedAt.UTC()
		page.Items = append(page.Items, log)
	}
	if more && len(logs) > 0 {
		next := base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(logs[len(logs)-1].ID, 10)))
		page.NextCursor = &next
	}
	return page, nil
}

func boundedRunText(field, value string, max int) (string, BookingFieldErrors) {
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		return "", BookingFieldErrors{field: field + " is required"}
	case utf8.RuneCountInString(value) > max:
		return "", BookingFieldErrors{field: field + " is too long"}
	case runLogSecretPattern.MatchString(value):
		return "", BookingFieldErrors{field: field + " must not contain identity or credential values"}
	}
	return value, nil
}

// validateResultURL accepts absolute HTTPS result links and rejects links
// carrying session or payment material. The backend never fetches the URL.
func validateResultURL(field, value string) (string, BookingFieldErrors) {
	value = strings.TrimSpace(value)
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return "", BookingFieldErrors{field: field + " must be an absolute HTTPS URL"}
	}
	// Fragments can carry tokens without ever reaching the provider. Raw
	// query keys are split manually because url.Query drops semicolon pairs.
	if parsed.Fragment != "" {
		return "", BookingFieldErrors{field: field + " must not carry a fragment"}
	}
	for _, pair := range strings.FieldsFunc(parsed.RawQuery, func(r rune) bool { return r == '&' || r == ';' }) {
		key, _, _ := strings.Cut(pair, "=")
		key, err := url.QueryUnescape(key)
		if err != nil {
			return "", BookingFieldErrors{field: field + " must be an absolute HTTPS URL"}
		}
		normalized := strings.ToLower(key)
		for _, denied := range []string{"token", "secret", "session", "password", "auth", "card", "cvv", "payment"} {
			if strings.Contains(normalized, denied) {
				return "", BookingFieldErrors{field: field + " must not carry session or payment secrets"}
			}
		}
	}
	return value, nil
}

const (
	maxRunAttemptID   = 200
	maxRunReportID    = 200
	maxReportLogs     = 200
	runReadinessGrace = 10 * time.Minute
)

// runIdentifierPattern keeps client-generated attempt and report IDs to a
// bounded, log-safe alphabet.
var runIdentifierPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]+$`)

// RunAttemptInput identifies one agent run attempt and the booking revision
// the app prepared.
type RunAttemptInput struct {
	AttemptID        string `json:"attempt_id"`
	ExpectedRevision int64  `json:"expected_revision"`
}

// RunReportResultInput is the permit result in an agent report. The amount
// is a pointer so an omitted field is rejected instead of becoming zero.
type RunReportResultInput struct {
	RedirectURL  string `json:"redirect_url"`
	PermitPDFURL string `json:"permit_pdf_url"`
	AmountPaise  *int64 `json:"amount_paise"`
}

// AgentRunReportInput carries one report and its buffered step logs.
type AgentRunReportInput struct {
	AttemptID        string                `json:"attempt_id"`
	ReportID         string                `json:"report_id"`
	ExpectedRevision int64                 `json:"expected_revision"`
	Outcome          string                `json:"outcome"`
	Result           *RunReportResultInput `json:"result"`
	Logs             []RecordRunLogInput   `json:"logs"`
}

// AgentRunState is the accepted state of one agent run operation.
type AgentRunState struct {
	AttemptID string              `json:"attempt_id"`
	Status    model.BookingStatus `json:"status"`
	ExpiresAt *time.Time          `json:"expires_at,omitempty"`
	StartedAt *time.Time          `json:"started_at,omitempty"`
}

// AgentRunReport is the accepted outcome of one report. A retry returns the
// same status, report ID and canonical result.
type AgentRunReport struct {
	AttemptID string               `json:"attempt_id"`
	ReportID  string               `json:"report_id"`
	Status    model.BookingStatus  `json:"status"`
	Result    *model.BookingResult `json:"result"`
}

func bookingAgent(u *model.User) error {
	if u == nil || u.MustChangePassword() || !u.HasRole(model.RoleAgent) {
		return ErrBookingPermission
	}
	return nil
}

func validateRunIdentifier(field, value string, max int) (string, BookingFieldErrors) {
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		return "", BookingFieldErrors{field: field + " is required"}
	case utf8.RuneCountInString(value) > max:
		return "", BookingFieldErrors{field: field + " is too long"}
	case !runIdentifierPattern.MatchString(value):
		return "", BookingFieldErrors{field: field + " must use letters, digits, '.', '_', ':' or '-'"}
	}
	return value, nil
}

func validateRunAttemptInput(in RunAttemptInput) (RunAttemptInput, error) {
	errs := BookingFieldErrors{}
	attempt, e := validateRunIdentifier("attempt_id", in.AttemptID, maxRunAttemptID)
	errs = MergeBookingFieldErrors(errs, e)
	if in.ExpectedRevision < 1 {
		errs["expected_revision"] = "expected_revision is required"
	}
	if len(errs) > 0 {
		return in, errs
	}
	in.AttemptID = attempt
	return in, nil
}

// Readiness records that the assigned agent's app loaded the site for one
// attempt. The live readiness expires on its own or when the app withdraws it.
func (s *BookingService) Readiness(u *model.User, id string, in RunAttemptInput) (*AgentRunState, error) {
	if err := bookingAgent(u); err != nil {
		return nil, err
	}
	in, err := validateRunAttemptInput(in)
	if err != nil {
		return nil, err
	}
	if s.runs == nil {
		return nil, errors.New("booking run records are not configured")
	}
	attempt, err := s.runs.Ready(id, u.ID, in.AttemptID, in.ExpectedRevision, time.Now(), runReadinessGrace, s.testRunsOK)
	if err != nil {
		return nil, err
	}
	return &AgentRunState{AttemptID: attempt.AttemptID, Status: model.BookingStatusReady, ExpiresAt: attempt.ReadyExpiresAt}, nil
}

// ReleaseReadiness withdraws an unstarted attempt and returns the booking to
// CREATED. A retry of the same release is a no-op.
func (s *BookingService) ReleaseReadiness(u *model.User, id string, in RunAttemptInput) error {
	if err := bookingAgent(u); err != nil {
		return err
	}
	in, err := validateRunAttemptInput(in)
	if err != nil {
		return err
	}
	if s.runs == nil {
		return errors.New("booking run records are not configured")
	}
	return s.runs.ReleaseReadiness(id, u.ID, in.AttemptID, in.ExpectedRevision)
}

// StartRun claims the scheduled start for the live ready attempt. A retry
// for the same attempt resolves to the current status.
func (s *BookingService) StartRun(u *model.User, id string, in RunAttemptInput) (*AgentRunState, error) {
	if err := bookingAgent(u); err != nil {
		return nil, err
	}
	in, err := validateRunAttemptInput(in)
	if err != nil {
		return nil, err
	}
	if s.runs == nil {
		return nil, errors.New("booking run records are not configured")
	}
	attempt, status, err := s.runs.Start(id, u.ID, in.AttemptID, in.ExpectedRevision, time.Now(), s.testRunsOK)
	if err != nil {
		return nil, err
	}
	return &AgentRunState{AttemptID: attempt.AttemptID, Status: status, StartedAt: attempt.StartedAt}, nil
}

// ProgressRun moves a claimed attempt to BOOKING before a permit result is
// accepted.
func (s *BookingService) ProgressRun(u *model.User, id string, in RunAttemptInput) (*AgentRunState, error) {
	if err := bookingAgent(u); err != nil {
		return nil, err
	}
	in, err := validateRunAttemptInput(in)
	if err != nil {
		return nil, err
	}
	if s.runs == nil {
		return nil, errors.New("booking run records are not configured")
	}
	if err := s.runs.Progress(id, u.ID, in.AttemptID, in.ExpectedRevision, s.testRunsOK); err != nil {
		return nil, err
	}
	return &AgentRunState{AttemptID: in.AttemptID, Status: model.BookingStatusBooking}, nil
}

// ReportRun commits the accepted outcome and step logs for the claimed
// attempt. PERMIT stores the real result atomically; FAILED stores no result;
// TEST_COMPLETED is the approved dry-run outcome.
func (s *BookingService) ReportRun(u *model.User, id string, in AgentRunReportInput) (*AgentRunReport, error) {
	if err := bookingAgent(u); err != nil {
		return nil, err
	}
	errs := BookingFieldErrors{}
	attemptID, e := validateRunIdentifier("attempt_id", in.AttemptID, maxRunAttemptID)
	errs = MergeBookingFieldErrors(errs, e)
	reportID, e := validateRunIdentifier("report_id", in.ReportID, maxRunReportID)
	errs = MergeBookingFieldErrors(errs, e)
	if in.ExpectedRevision < 1 {
		errs["expected_revision"] = "expected_revision is required"
	}
	outcome := model.BookingStatus(strings.ToUpper(strings.TrimSpace(in.Outcome)))
	switch outcome {
	case model.BookingStatusPermit:
		if in.Result == nil {
			errs["result"] = "result is required when outcome is PERMIT"
		}
	case model.BookingStatusFailed, model.BookingStatusTestCompleted:
		if in.Result != nil {
			errs["result"] = "result must be omitted unless outcome is PERMIT"
		}
	default:
		errs["outcome"] = "outcome must be PERMIT, FAILED or TEST_COMPLETED"
	}
	if len(in.Logs) > maxReportLogs {
		errs["logs"] = "logs must contain at most 200 entries"
	}
	logs := make([]model.BookingRunLog, 0, len(in.Logs))
	for i, entry := range in.Logs {
		eventID, e := boundedRunText("event_id", entry.EventID, maxRunEventID)
		errs = MergeBookingFieldErrors(errs, prefixRunLogErrors(i, e))
		phase, e := boundedRunText("phase", entry.Phase, maxRunPhase)
		errs = MergeBookingFieldErrors(errs, prefixRunLogErrors(i, e))
		step, e := boundedRunText("step", entry.Step, maxRunStep)
		errs = MergeBookingFieldErrors(errs, prefixRunLogErrors(i, e))
		text, e := boundedRunText("outcome", entry.Outcome, maxRunOutcome)
		errs = MergeBookingFieldErrors(errs, prefixRunLogErrors(i, e))
		if entry.DurationMS < 0 {
			errs["logs["+strconv.Itoa(i)+"].duration_ms"] = "duration_ms must not be negative"
		}
		logs = append(logs, model.BookingRunLog{
			EventID: eventID, Phase: phase, Step: step, Outcome: text, DurationMS: entry.DurationMS,
		})
	}
	var result *model.BookingResult
	if outcome == model.BookingStatusPermit && in.Result != nil {
		redirect, e := validateResultURL("result.redirect_url", in.Result.RedirectURL)
		errs = MergeBookingFieldErrors(errs, e)
		permit, e := validateResultURL("result.permit_pdf_url", in.Result.PermitPDFURL)
		errs = MergeBookingFieldErrors(errs, e)
		var amount int64
		if in.Result.AmountPaise == nil {
			errs["result.amount_paise"] = "amount_paise is required"
		} else {
			amount = *in.Result.AmountPaise
			if amount < 0 {
				errs["result.amount_paise"] = "amount_paise must not be negative"
			}
		}
		result = &model.BookingResult{RedirectURL: redirect, PermitPDFURL: permit, AmountPaise: amount}
	}
	if len(errs) > 0 {
		return nil, errs
	}
	if s.runs == nil {
		return nil, errors.New("booking run records are not configured")
	}
	attempt, canonical, err := s.runs.Report(id, u.ID, attemptID, reportID, in.ExpectedRevision,
		outcome, result, reportFingerprint(outcome, result, logs), logs, s.testRunsOK)
	if err != nil {
		return nil, err
	}
	status := model.BookingStatusPermit
	if attempt.ReportedStatus != nil {
		status = *attempt.ReportedStatus
	}
	return &AgentRunReport{AttemptID: attempt.AttemptID, ReportID: reportID, Status: status, Result: canonical}, nil
}

func prefixRunLogErrors(index int, errs BookingFieldErrors) BookingFieldErrors {
	if len(errs) == 0 {
		return nil
	}
	out := make(BookingFieldErrors, len(errs))
	for field, message := range errs {
		out["logs["+strconv.Itoa(index)+"]."+field] = message
	}
	return out
}

// reportFingerprint binds a replay to the exact accepted payload.
func reportFingerprint(outcome model.BookingStatus, result *model.BookingResult, logs []model.BookingRunLog) string {
	payload := struct {
		Outcome      model.BookingStatus   `json:"outcome"`
		RedirectURL  string                `json:"redirect_url,omitempty"`
		PermitPDFURL string                `json:"permit_pdf_url,omitempty"`
		AmountPaise  int64                 `json:"amount_paise"`
		Logs         []model.BookingRunLog `json:"logs"`
	}{Outcome: outcome, Logs: logs}
	if result != nil {
		payload.RedirectURL = result.RedirectURL
		payload.PermitPDFURL = result.PermitPDFURL
		payload.AmountPaise = result.AmountPaise
	}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// CleanupRunReadiness expires abandoned attempts and returns unstarted
// bookings to CREATED.
func (s *BookingService) CleanupRunReadiness() (int, error) {
	if s.runs == nil {
		return 0, nil
	}
	return s.runs.CleanupReadiness(time.Now())
}
