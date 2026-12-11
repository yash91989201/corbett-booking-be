package service

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
)

type runFixture struct {
	status        model.BookingStatus
	result        *model.BookingResult
	logs          []model.BookingRunLog
	completeErr   error
	lastAllowTest bool
}

func (f *runFixture) Transition(id string, next model.BookingStatus, allowTest bool) error {
	f.lastAllowTest = allowTest
	f.status = next
	return nil
}

func (f *runFixture) Complete(id string, result model.BookingResult) error {
	if f.completeErr != nil {
		return f.completeErr
	}
	f.result = &result
	f.status = model.BookingStatusPermit
	return nil
}

func (f *runFixture) CompleteTest(id string) error {
	f.status = model.BookingStatusTestCompleted
	return nil
}

func (f *runFixture) AppendLog(log *model.BookingRunLog) (bool, error) {
	for _, existing := range f.logs {
		if existing.EventID != log.EventID {
			continue
		}
		if existing.Phase != log.Phase || existing.Step != log.Step ||
			existing.Outcome != log.Outcome || existing.DurationMS != log.DurationMS {
			return false, repository.ErrBookingRunConflict
		}
		return false, nil
	}
	f.logs = append(f.logs, *log)
	return true, nil
}

func (f *runFixture) ListLogs(bookingID string, afterID int64, limit int) ([]model.BookingRunLog, bool, error) {
	out := []model.BookingRunLog{}
	for _, log := range f.logs {
		if log.BookingID == bookingID && log.ID > afterID {
			out = append(out, log)
		}
	}
	more := len(out) > limit
	if more {
		out = out[:limit]
	}
	return out, more, nil
}

func TestBookingRunValidationAndReplay(t *testing.T) {
	cipher := changeTestCipher(t)
	f := &bookingFixture{}
	b := seedChangeBooking(t, cipher, f)
	runs := &runFixture{status: model.BookingStatusCreated}
	s := NewBookingService(f, cipher)
	s.UseRunRecords(runs)

	if err := s.TransitionRun(b.ID, model.BookingStatusPermit); !errors.Is(err, repository.ErrBookingInvalidStatus) {
		t.Fatalf("PERMIT transition error = %v", err)
	}
	if err := s.TransitionRun(b.ID, model.BookingStatusStarted); err != nil || runs.status != model.BookingStatusStarted {
		t.Fatalf("STARTED transition = %v, status = %s", err, runs.status)
	}

	valid := CompleteRunInput{
		RedirectURL:  " https://provider.example/booking/1 ",
		PermitPDFURL: "https://provider.example/permit/1.pdf",
		AmountPaise:  250,
	}
	for _, in := range []CompleteRunInput{
		{RedirectURL: "http://provider.example/1", PermitPDFURL: valid.PermitPDFURL},
		{RedirectURL: "https://user:pass@provider.example/1", PermitPDFURL: valid.PermitPDFURL},
		{RedirectURL: "https://provider.example/1?session=abc", PermitPDFURL: valid.PermitPDFURL},
		{RedirectURL: "https://provider.example/1?session=abc;foo=bar", PermitPDFURL: valid.PermitPDFURL},
		{RedirectURL: "https://provider.example/1#access_token=abc", PermitPDFURL: valid.PermitPDFURL},
		{RedirectURL: "https://provider.example/1?%74oken=abc", PermitPDFURL: valid.PermitPDFURL},
		{RedirectURL: valid.RedirectURL, PermitPDFURL: valid.PermitPDFURL, AmountPaise: -1},
	} {
		err := s.CompleteRun(b.ID, in)
		var fields BookingFieldErrors
		if !errors.As(err, &fields) || len(fields) == 0 {
			t.Fatalf("CompleteRun(%+v) error = %v, want field errors", in, err)
		}
	}
	if runs.result != nil {
		t.Fatalf("invalid input persisted a result: %#v", runs.result)
	}
	if err := s.CompleteRun(b.ID, valid); err != nil {
		t.Fatalf("CompleteRun() error = %v", err)
	}
	if runs.result == nil || runs.result.RedirectURL != "https://provider.example/booking/1" || runs.status != model.BookingStatusPermit {
		t.Fatalf("result = %#v, status = %s", runs.result, runs.status)
	}

	log := RecordRunLogInput{EventID: "event-1", Phase: "open", Step: "open-site", Outcome: "opened", DurationMS: 12}
	if err := s.RecordRunLog(b.ID, log); err != nil {
		t.Fatalf("RecordRunLog() error = %v", err)
	}
	if err := s.RecordRunLog(b.ID, log); err != nil {
		t.Fatalf("replayed RecordRunLog() error = %v", err)
	}
	if len(runs.logs) != 1 {
		t.Fatalf("logs = %#v", runs.logs)
	}
	conflicting := log
	conflicting.Outcome = "failed"
	if err := s.RecordRunLog(b.ID, conflicting); !errors.Is(err, repository.ErrBookingRunConflict) {
		t.Fatalf("conflicting RecordRunLog() error = %v", err)
	}

	for _, in := range []RecordRunLogInput{
		{EventID: "", Phase: "p", Step: "s", Outcome: "o"},
		{EventID: "e", Phase: "", Step: "s", Outcome: "o"},
		{EventID: "e", Phase: "p", Step: "s", Outcome: ""},
		{EventID: "e", Phase: "p", Step: "s", Outcome: "o", DurationMS: -1},
		{EventID: "e", Phase: "p", Step: "s", Outcome: strings.Repeat("x", maxRunOutcome+1)},
		{EventID: "e", Phase: "p", Step: "s", Outcome: "token=abc123"},
		{EventID: "e", Phase: "p", Step: "s", Outcome: "aadhaar 123412341234"},
		{EventID: "e", Phase: "p", Step: "s", Outcome: "card 1234 5678 9012 3456"},
		{EventID: "e", Phase: "p", Step: "s", Outcome: "otp 123456"},
		{EventID: "session=abc", Phase: "p", Step: "s", Outcome: "opened"},
	} {
		err := s.RecordRunLog(b.ID, in)
		var fields BookingFieldErrors
		if !errors.As(err, &fields) || len(fields) == 0 {
			t.Fatalf("RecordRunLog(%+v) error = %v, want field errors", in, err)
		}
	}
	if err := s.RecordRunLog(b.ID, RecordRunLogInput{
		EventID: "event-2", Phase: "open", Step: "open-site", Outcome: "session started",
	}); err != nil {
		t.Fatalf("benign outcome error = %v", err)
	}
}

func TestBookingRunLogsAuthorizationAndPagination(t *testing.T) {
	cipher := changeTestCipher(t)
	f := &bookingFixture{}
	b := seedChangeBooking(t, cipher, f)
	at := time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC)
	runs := &runFixture{logs: []model.BookingRunLog{
		{ID: 1, BookingID: b.ID, EventID: "event-1", Phase: "open", Step: "open-site", Outcome: "opened", CreatedAt: at},
		{ID: 2, BookingID: b.ID, EventID: "event-2", Phase: "book", Step: "submit", Outcome: "booked", CreatedAt: at.Add(time.Second)},
	}}
	s := NewBookingService(f, cipher)
	s.UseRunRecords(runs)

	admin := changeAdmin()
	agent := &model.User{ID: "agent-a", Role: new(model.RoleAgent)}
	other := &model.User{ID: "agent-b", Role: new(model.RoleAgent)}

	page, err := s.Logs(admin, b.ID, "", 1)
	if err != nil {
		t.Fatalf("admin Logs() error = %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].EventID != "event-1" || page.NextCursor == nil {
		t.Fatalf("page = %#v", page)
	}
	if !page.Items[0].CreatedAt.Equal(at) {
		t.Fatalf("created_at = %v", page.Items[0].CreatedAt)
	}
	next, err := s.Logs(agent, b.ID, *page.NextCursor, 1)
	if err != nil {
		t.Fatalf("agent Logs() error = %v", err)
	}
	if len(next.Items) != 1 || next.Items[0].EventID != "event-2" || next.NextCursor != nil {
		t.Fatalf("next page = %#v", next)
	}
	if _, err := s.Logs(other, b.ID, "", 0); !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("other agent Logs() error = %v", err)
	}
	for _, cursor := range []string{"not-base64!", base64.RawURLEncoding.EncodeToString([]byte("0"))} {
		var fields BookingFieldErrors
		if _, err := s.Logs(admin, b.ID, cursor, 0); !errors.As(err, &fields) {
			t.Fatalf("cursor %q error = %v", cursor, err)
		}
	}
	var fields BookingFieldErrors
	if _, err := s.Logs(admin, b.ID, "", 101); !errors.As(err, &fields) {
		t.Fatalf("limit error = %v", err)
	}
}

func TestBookingRunDryRunGate(t *testing.T) {
	cipher := changeTestCipher(t)
	f := &bookingFixture{}
	b := seedChangeBooking(t, cipher, f)
	runs := &runFixture{status: model.BookingStatusCreated}
	s := NewBookingService(f, cipher)
	s.UseRunRecords(runs)

	if err := s.TransitionRun(b.ID, model.BookingStatusStarted); err != nil {
		t.Fatalf("TransitionRun() error = %v", err)
	}
	if runs.lastAllowTest {
		t.Fatal("transition allowed a test before dry-run approval")
	}
	if err := s.CompleteTestRun(b.ID); !errors.Is(err, repository.ErrBookingTestRun) {
		t.Fatalf("unapproved CompleteTestRun() error = %v", err)
	}
	if runs.status == model.BookingStatusTestCompleted {
		t.Fatal("unapproved completion changed the status")
	}

	s.UseDryRun(true)
	if err := s.TransitionRun(b.ID, model.BookingStatusBooking); err != nil {
		t.Fatalf("approved TransitionRun() error = %v", err)
	}
	if !runs.lastAllowTest {
		t.Fatal("approved transition did not reach the repository")
	}
	if err := s.CompleteTestRun(b.ID); err != nil {
		t.Fatalf("CompleteTestRun() error = %v", err)
	}
	if runs.status != model.BookingStatusTestCompleted || runs.result != nil {
		t.Fatalf("completed test = %s, result = %#v", runs.status, runs.result)
	}
}

func (f *runFixture) Ready(string, string, string, int64, time.Time, time.Duration, bool) (*model.BookingRunAttempt, error) {
	return nil, errors.New("agent run repository is not configured in this fixture")
}

func (f *runFixture) ReleaseReadiness(string, string, string, int64) error {
	return errors.New("agent run repository is not configured in this fixture")
}

func (f *runFixture) Start(string, string, string, int64, time.Time, bool) (*model.BookingRunAttempt, model.BookingStatus, error) {
	return nil, "", errors.New("agent run repository is not configured in this fixture")
}

func (f *runFixture) Progress(string, string, string, int64, bool) error {
	return errors.New("agent run repository is not configured in this fixture")
}

func (f *runFixture) Report(string, string, string, string, int64, model.BookingStatus, *model.BookingResult, string, []model.BookingRunLog, bool) (*model.BookingRunAttempt, *model.BookingResult, error) {
	return nil, nil, errors.New("agent run repository is not configured in this fixture")
}

func (f *runFixture) CleanupReadiness(time.Time) (int, error) {
	return 0, nil
}
