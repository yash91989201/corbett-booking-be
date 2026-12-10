package service

import (
	"encoding/base64"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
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
