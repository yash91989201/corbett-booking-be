package api_test

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/yash91989201/corbett-booking-be/internal/model"
)

type agentRunStateAnswer struct {
	AttemptID string  `json:"attempt_id"`
	Status    string  `json:"status"`
	ExpiresAt *string `json:"expires_at"`
	StartedAt *string `json:"started_at"`
}

type agentRunReportAnswer struct {
	AttemptID string `json:"attempt_id"`
	ReportID  string `json:"report_id"`
	Status    string `json:"status"`
	Result    *struct {
		RedirectURL  string `json:"redirect_url"`
		PermitPDFURL string `json:"permit_pdf_url"`
		AmountPaise  int64  `json:"amount_paise"`
	} `json:"result"`
}

type agentRunDetailAnswer struct {
	Booking struct {
		Status        string  `json:"status"`
		AgentFeedback *string `json:"agent_feedback"`
		Result        *struct {
			RedirectURL  string `json:"redirect_url"`
			PermitPDFURL string `json:"permit_pdf_url"`
			AmountPaise  int64  `json:"amount_paise"`
		} `json:"result"`
	} `json:"booking"`
}

func runAttemptBody(attemptID string, revision int64) string {
	return fmt.Sprintf(`{"attempt_id":%q,"expected_revision":%d}`, attemptID, revision)
}

func runReportBody(attemptID, reportID, outcome, result string, logs ...string) string {
	body := fmt.Sprintf(`{"attempt_id":%q,"report_id":%q,"expected_revision":1,"outcome":%q`, attemptID, reportID, outcome)
	if result != "" {
		body += `,"result":` + result
	}
	body += `,"logs":[` + strings.Join(logs, ",") + `]}`
	return body
}

func runLogBody(eventID, outcome string) string {
	return fmt.Sprintf(`{"event_id":%q,"phase":"open","step":"load-site","outcome":%q,"duration_ms":12}`, eventID, outcome)
}

func permitResult(amount int64) string {
	return fmt.Sprintf(`{"redirect_url":"https://provider.example/booking/1","permit_pdf_url":"https://provider.example/permit/1.pdf","amount_paise":%d}`, amount)
}

func moveSchedulePast(t *testing.T, e *apiEnvironment, id string) {
	t.Helper()
	if _, err := e.database.Exec(`UPDATE bookings SET scheduled_at = CURRENT_TIMESTAMP - INTERVAL '1 minute' WHERE id = $1`, id); err != nil {
		t.Fatalf("move schedule past: %v", err)
	}
}

func TestBookingAgentReadinessStartAndReportHTTP(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "run-admin", "run-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "run-agent", "run-agent@example.com", model.RoleAgent, testPassword, nil)
	other := seedStaff(t, e, "run-other", "run-other@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	oc := e.signIn(t, other.ID)
	created := createBooking(t, e, ac, agent.ID)
	id := created.Booking.ID
	readinessPath := "/api/v1/bookings/" + id + "/readiness"
	startPath := "/api/v1/bookings/" + id + "/start"
	progressPath := "/api/v1/bookings/" + id + "/progress"
	reportPath := "/api/v1/bookings/" + id + "/report"

	// Only the current assigned agent with a normal cookie session may write.
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: readinessPath, body: runAttemptBody("attempt-1", 1)}), 401)
	expectError(t, sendRawBookingRequest(t, e, rawBookingRequest{method: http.MethodPost, path: readinessPath,
		cookie: gc, body: runAttemptBody("attempt-1", 1)}), http.StatusForbidden, "forbidden")
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: readinessPath, cookie: ac, body: runAttemptBody("attempt-1", 1)}), http.StatusForbidden, "forbidden")
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: readinessPath, cookie: oc, body: runAttemptBody("attempt-1", 1)}), http.StatusNotFound, "not_found")
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: readinessPath, cookie: gc, body: runAttemptBody("attempt-1", 2)}), http.StatusConflict, "stale_revision")

	ready := e.send(t, apiRequest{method: http.MethodPost, path: readinessPath, cookie: gc, body: runAttemptBody("attempt-1", 1)})
	expectStatus(t, ready, http.StatusOK)
	state := decodeBody[agentRunStateAnswer](t, ready)
	if state.AttemptID != "attempt-1" || state.Status != "READY" || state.ExpiresAt == nil {
		t.Fatalf("readiness = %#v", state)
	}
	retry := e.send(t, apiRequest{method: http.MethodPost, path: readinessPath, cookie: gc, body: runAttemptBody("attempt-1", 1)})
	expectStatus(t, retry, http.StatusOK)
	if decodeBody[agentRunStateAnswer](t, retry).AttemptID != "attempt-1" {
		t.Fatal("identical readiness retry did not reuse the attempt")
	}
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: readinessPath, cookie: gc, body: runAttemptBody("attempt-2", 1)}), http.StatusConflict, "stale_attempt")

	for _, cookie := range []string{ac, gc} {
		detail := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + id, cookie: cookie})
		expectStatus(t, detail, http.StatusOK)
		if got := decodeBody[agentRunDetailAnswer](t, detail).Booking.Status; got != "READY" {
			t.Fatalf("detail status = %q, want READY", got)
		}
	}
	list := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings", cookie: ac})
	expectStatus(t, list, http.StatusOK)
	if !strings.Contains(list.Body.String(), `"status":"READY"`) {
		t.Fatalf("list = %s", list.Body.String())
	}
	if strings.Contains(list.Body.String(), "redirect_url") || strings.Contains(list.Body.String(), "permit_pdf_url") {
		t.Fatalf("list leaked result data: %s", list.Body.String())
	}

	// READY blocks configuration edits and test creation but keeps feedback.
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/bookings/" + id, cookie: ac,
		body: `{"expected_revision":1,"name":"Renamed"}`}), http.StatusConflict)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodDelete, path: "/api/v1/bookings/" + id, cookie: ac}), http.StatusConflict)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings/" + id + "/test", cookie: ac,
		body: bookingTestBody("", "2030-01-01T09:00:00Z", "2029-12-30", "2029-12-31")}), http.StatusConflict)
	feedback := e.send(t, apiRequest{method: http.MethodPut, path: "/api/v1/bookings/" + id + "/feedback", cookie: gc,
		body: `{"agent_feedback":"Site opened"}`})
	expectStatus(t, feedback, http.StatusNoContent)
	detail := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + id, cookie: gc})
	view := decodeBody[agentRunDetailAnswer](t, detail)
	if view.Booking.Status != "READY" || view.Booking.AgentFeedback == nil || *view.Booking.AgentFeedback != "Site opened" {
		t.Fatalf("feedback changed more than feedback: %#v", view.Booking)
	}

	// Withdrawal returns the booking to CREATED and is idempotent.
	expectError(t, e.send(t, apiRequest{method: http.MethodDelete, path: readinessPath, cookie: oc,
		body: runAttemptBody("attempt-1", 1)}), http.StatusNotFound, "not_found")
	expectStatus(t, e.send(t, apiRequest{method: http.MethodDelete, path: readinessPath, cookie: gc,
		body: runAttemptBody("attempt-1", 1)}), http.StatusNoContent)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodDelete, path: readinessPath, cookie: gc,
		body: runAttemptBody("attempt-1", 1)}), http.StatusNoContent)
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: readinessPath, cookie: gc,
		body: runAttemptBody("attempt-1", 1)}), http.StatusConflict, "stale_attempt")
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: progressPath, cookie: gc,
		body: runAttemptBody("attempt-1", 1)}), http.StatusConflict, "stale_attempt")

	// A fresh attempt must wait for the scheduled instant.
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: readinessPath, cookie: gc,
		body: runAttemptBody("attempt-2", 1)}), http.StatusOK)
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: startPath, cookie: gc,
		body: runAttemptBody("attempt-2", 1)}), http.StatusConflict, "start_too_early")
	moveSchedulePast(t, e, id)
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: startPath, cookie: gc,
		body: runAttemptBody("attempt-1", 1)}), http.StatusConflict, "stale_attempt")
	started := e.send(t, apiRequest{method: http.MethodPost, path: startPath, cookie: gc,
		body: runAttemptBody("attempt-2", 1)})
	expectStatus(t, started, http.StatusOK)
	startState := decodeBody[agentRunStateAnswer](t, started)
	if startState.Status != "STARTED" || startState.StartedAt == nil {
		t.Fatalf("start = %#v", startState)
	}
	retriedStart := e.send(t, apiRequest{method: http.MethodPost, path: startPath, cookie: gc,
		body: runAttemptBody("attempt-2", 1)})
	expectStatus(t, retriedStart, http.StatusOK)
	if decodeBody[agentRunStateAnswer](t, retriedStart).AttemptID != "attempt-2" {
		t.Fatal("start retry did not resolve to the same attempt")
	}
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: readinessPath, cookie: gc,
		body: runAttemptBody("attempt-3", 1)}), http.StatusConflict, "invalid_run_state")

	progress := e.send(t, apiRequest{method: http.MethodPost, path: progressPath, cookie: gc,
		body: runAttemptBody("attempt-2", 1)})
	expectStatus(t, progress, http.StatusOK)
	if decodeBody[agentRunStateAnswer](t, progress).Status != "BOOKING" {
		t.Fatal("progress did not move the run to BOOKING")
	}
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: progressPath, cookie: gc,
		body: runAttemptBody("attempt-2", 1)}), http.StatusOK)

	// A permit report stores the result and logs atomically.
	report := runReportBody("attempt-2", "report-1", "PERMIT", permitResult(9900),
		runLogBody("event-1", "site opened"), runLogBody("event-2", "permit reached"))
	accepted := e.send(t, apiRequest{method: http.MethodPost, path: reportPath, cookie: gc, body: report})
	expectStatus(t, accepted, http.StatusOK)
	answer := decodeBody[agentRunReportAnswer](t, accepted)
	if answer.Status != "PERMIT" || answer.Result == nil || answer.Result.AmountPaise != 9900 {
		t.Fatalf("report = %#v", answer)
	}
	detail = e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + id, cookie: gc})
	view = decodeBody[agentRunDetailAnswer](t, detail)
	if view.Booking.Status != "PERMIT" || view.Booking.Result == nil || view.Booking.Result.PermitPDFURL != "https://provider.example/permit/1.pdf" {
		t.Fatalf("detail = %#v", view.Booking)
	}
	logs := decodeBody[runLogTestPage](t, e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + id + "/logs", cookie: gc}))
	if len(logs.Items) != 2 {
		t.Fatalf("logs = %#v", logs)
	}

	// The lost acknowledgment retry returns the accepted outcome; changed
	// payloads or a new report ID conflict without duplicate writes.
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: reportPath, cookie: gc, body: report}), http.StatusOK)
	logs = decodeBody[runLogTestPage](t, e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + id + "/logs", cookie: gc}))
	if len(logs.Items) != 2 {
		t.Fatalf("replay duplicated logs: %#v", logs)
	}
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: reportPath, cookie: gc,
		body: runReportBody("attempt-2", "report-1", "PERMIT", permitResult(9901),
			runLogBody("event-1", "site opened"), runLogBody("event-2", "permit reached"))}), http.StatusConflict, "run_conflict")
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: reportPath, cookie: gc,
		body: runReportBody("attempt-2", "report-2", "PERMIT", permitResult(9900),
			runLogBody("event-1", "site opened"), runLogBody("event-2", "permit reached"))}), http.StatusConflict, "run_conflict")
}

func TestBookingAgentFailureReportRollsBackLogs(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "fail-admin", "fail-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "fail-agent", "fail-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	id := createBooking(t, e, ac, agent.ID).Booking.ID
	path := "/api/v1/bookings/" + id

	if _, err := e.database.Exec(`UPDATE bookings SET scheduled_at = CURRENT_TIMESTAMP - INTERVAL '1 minute' WHERE id = $1`, id); err != nil {
		t.Fatalf("move schedule past: %v", err)
	}
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/readiness", cookie: gc,
		body: runAttemptBody("fail-attempt", 1)}), http.StatusOK)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/start", cookie: gc,
		body: runAttemptBody("fail-attempt", 1)}), http.StatusOK)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/progress", cookie: gc,
		body: runAttemptBody("fail-attempt", 1)}), http.StatusOK)
	if _, err := e.database.Exec(`INSERT INTO booking_logs (booking_id, event_id, phase, step, outcome, duration_ms)
		VALUES ($1, 'event-seed', 'open', 'load-site', 'opened', 5)`, id); err != nil {
		t.Fatalf("seed log: %v", err)
	}

	conflicting := runReportBody("fail-attempt", "fail-report", "FAILED", "",
		runLogBody("event-new", "new step"),
		`{"event_id":"event-seed","phase":"open","step":"load-site","outcome":"changed","duration_ms":5}`)
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/report", cookie: gc, body: conflicting}), http.StatusConflict, "run_conflict")

	detail := decodeBody[agentRunDetailAnswer](t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: gc}))
	if detail.Booking.Status != "BOOKING" || detail.Booking.Result != nil {
		t.Fatalf("failed transaction changed the booking: %#v", detail.Booking)
	}
	logs := decodeBody[runLogTestPage](t, e.send(t, apiRequest{method: http.MethodGet, path: path + "/logs", cookie: gc}))
	if len(logs.Items) != 1 || logs.Items[0].EventID != "event-seed" {
		t.Fatalf("failed transaction partially wrote logs: %#v", logs)
	}

	failed := runReportBody("fail-attempt", "fail-report", "FAILED", "",
		runLogBody("event-new", "new step"),
		`{"event_id":"event-seed","phase":"open","step":"load-site","outcome":"opened","duration_ms":5}`)
	accepted := e.send(t, apiRequest{method: http.MethodPost, path: path + "/report", cookie: gc, body: failed})
	expectStatus(t, accepted, http.StatusOK)
	if decodeBody[agentRunReportAnswer](t, accepted).Status != "FAILED" {
		t.Fatal("failure report did not reach FAILED")
	}
	detail = decodeBody[agentRunDetailAnswer](t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: gc}))
	if detail.Booking.Status != "FAILED" || detail.Booking.Result != nil {
		t.Fatalf("failure result = %#v", detail.Booking)
	}
	logs = decodeBody[runLogTestPage](t, e.send(t, apiRequest{method: http.MethodGet, path: path + "/logs", cookie: gc}))
	if len(logs.Items) != 2 {
		t.Fatalf("accepted failure logs = %#v", logs)
	}
}

func TestBookingAgentDryRunIsolation(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "dry-admin", "dry-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "dry-agent", "dry-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	source := createBooking(t, e, ac, agent.ID)
	created := e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings/" + source.Booking.ID + "/test", cookie: ac,
		body: bookingTestBody("", "2030-01-01T09:00:00Z", "2029-12-30", "2029-12-31")})
	expectStatus(t, created, http.StatusCreated)
	id := decodeBody[testRunResult](t, created).Booking.ID
	path := "/api/v1/bookings/" + id

	// Without an approved dry-run consumer the test stays out of the agent run path.
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/readiness", cookie: gc,
		body: runAttemptBody("dry-attempt", 1)}), http.StatusConflict, "test_booking")
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/start", cookie: gc,
		body: runAttemptBody("dry-attempt", 1)}), http.StatusConflict, "test_booking")
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/progress", cookie: gc,
		body: runAttemptBody("dry-attempt", 1)}), http.StatusConflict, "test_booking")
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/report", cookie: gc,
		body: runReportBody("dry-attempt", "dry-report", "PERMIT", permitResult(100))}), http.StatusConflict, "test_booking")

	e.bookings.UseDryRun(true)
	moveSchedulePast(t, e, id)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/readiness", cookie: gc,
		body: runAttemptBody("dry-attempt", 1)}), http.StatusOK)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/start", cookie: gc,
		body: runAttemptBody("dry-attempt", 1)}), http.StatusOK)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/progress", cookie: gc,
		body: runAttemptBody("dry-attempt", 1)}), http.StatusOK)

	// A test cannot take the real completion path or create a result.
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/report", cookie: gc,
		body: runReportBody("dry-attempt", "dry-report", "PERMIT", permitResult(100), runLogBody("dry-1", "opened"))}), http.StatusConflict, "test_booking")
	detail := decodeBody[agentRunDetailAnswer](t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: gc}))
	if detail.Booking.Status != "BOOKING" || detail.Booking.Result != nil {
		t.Fatalf("rejected test report wrote a result: %#v", detail.Booking)
	}

	dry := runReportBody("dry-attempt", "dry-report", "TEST_COMPLETED", "", runLogBody("dry-1", "opened"))
	accepted := e.send(t, apiRequest{method: http.MethodPost, path: path + "/report", cookie: gc, body: dry})
	expectStatus(t, accepted, http.StatusOK)
	answer := decodeBody[agentRunReportAnswer](t, accepted)
	if answer.Status != "TEST_COMPLETED" || answer.Result != nil {
		t.Fatalf("dry run report = %#v", answer)
	}
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/report", cookie: gc, body: dry}), http.StatusOK)
	logs := decodeBody[runLogTestPage](t, e.send(t, apiRequest{method: http.MethodGet, path: path + "/logs", cookie: gc}))
	if len(logs.Items) != 1 {
		t.Fatalf("dry run replay duplicated logs: %#v", logs)
	}
}

func TestBookingAgentReadinessExpiryAndReleaseDoNotCrossAttempts(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "expiry-admin", "expiry-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "expiry-agent", "expiry-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	id := createBooking(t, e, ac, agent.ID).Booking.ID
	path := "/api/v1/bookings/" + id

	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/readiness", cookie: gc,
		body: runAttemptBody("expiry-1", 1)}), http.StatusOK)
	if _, err := e.database.Exec(`UPDATE booking_run_attempts
		SET ready_expires_at = CURRENT_TIMESTAMP - INTERVAL '1 minute'
		WHERE booking_id = $1 AND attempt_id = 'expiry-1'`, id); err != nil {
		t.Fatalf("expire readiness: %v", err)
	}
	changed, err := e.bookings.CleanupRunReadiness()
	if err != nil || changed != 1 {
		t.Fatalf("CleanupRunReadiness() = %d, %v; want 1", changed, err)
	}
	detail := decodeBody[agentRunDetailAnswer](t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: gc}))
	if detail.Booking.Status != "CREATED" {
		t.Fatalf("expired booking status = %q, want CREATED", detail.Booking.Status)
	}
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/start", cookie: gc,
		body: runAttemptBody("expiry-1", 1)}), http.StatusConflict, "stale_attempt")
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/readiness", cookie: gc,
		body: runAttemptBody("expiry-1", 1)}), http.StatusConflict, "stale_attempt")

	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/readiness", cookie: gc,
		body: runAttemptBody("expiry-2", 1)}), http.StatusOK)
	// Releasing the expired attempt must not disturb the live one.
	expectStatus(t, e.send(t, apiRequest{method: http.MethodDelete, path: path + "/readiness", cookie: gc,
		body: runAttemptBody("expiry-1", 1)}), http.StatusNoContent)
	detail = decodeBody[agentRunDetailAnswer](t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: gc}))
	if detail.Booking.Status != "READY" {
		t.Fatalf("stale release changed the live attempt: %q", detail.Booking.Status)
	}
}

func TestBookingAgentConcurrentStartClaimsOneAttempt(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "race-admin", "race-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "race-agent", "race-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	id := createBooking(t, e, ac, agent.ID).Booking.ID
	path := "/api/v1/bookings/" + id
	moveSchedulePast(t, e, id)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/readiness", cookie: gc,
		body: runAttemptBody("race-ready", 1)}), http.StatusOK)

	// Two devices race: the ready attempt and a stale second attempt. The
	// ready claim is serialized; the stale claim never dispatches a run.
	codes := make(chan int, 2)
	var wg sync.WaitGroup
	for _, attempt := range []string{"race-ready", "race-stale"} {
		wg.Add(1)
		go func(attempt string) {
			defer wg.Done()
			codes <- e.send(t, apiRequest{method: http.MethodPost, path: path + "/start", cookie: gc,
				body: runAttemptBody(attempt, 1)}).Code
		}(attempt)
	}
	wg.Wait()
	close(codes)
	seen := map[int]int{}
	for code := range codes {
		seen[code]++
	}
	if seen[http.StatusOK] != 1 || seen[http.StatusConflict] != 1 {
		t.Fatalf("start claim statuses = %#v", seen)
	}
	detail := decodeBody[agentRunDetailAnswer](t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: gc}))
	if detail.Booking.Status != "STARTED" {
		t.Fatalf("status = %q, want STARTED", detail.Booking.Status)
	}
}

func TestBookingAgentReportValidation(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "valid-admin", "valid-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "valid-agent", "valid-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	id := createBooking(t, e, ac, agent.ID).Booking.ID
	path := "/api/v1/bookings/" + id
	moveSchedulePast(t, e, id)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/readiness", cookie: gc,
		body: runAttemptBody("valid-attempt", 1)}), http.StatusOK)
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/start", cookie: gc,
		body: runAttemptBody("valid-attempt", 2)}), http.StatusConflict, "stale_revision")
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/start", cookie: gc,
		body: runAttemptBody("valid-attempt", 1)}), http.StatusOK)
	// A permit report before BOOKING is rejected without writing anything.
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/report", cookie: gc,
		body: runReportBody("valid-attempt", "early", "PERMIT", permitResult(1), runLogBody("early", "opened"))}), http.StatusConflict, "invalid_run_state")
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/progress", cookie: gc,
		body: runAttemptBody("valid-attempt", 1)}), http.StatusOK)
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/report", cookie: gc,
		body: runReportBody("other-attempt", "r0", "FAILED", "")}), http.StatusConflict, "stale_attempt")
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/report", cookie: gc,
		body: strings.Replace(runReportBody("valid-attempt", "r0", "FAILED", ""), `"expected_revision":1`, `"expected_revision":2`, 1)}), http.StatusConflict, "stale_revision")

	// A permit report needs the result and valid HTTPS links; malformed log
	// payloads are field errors.
	for name, body := range map[string]string{
		"missing result": runReportBody("valid-attempt", "r1", "PERMIT", "", runLogBody("e1", "opened")),
		"missing amount": runReportBody("valid-attempt", "r1", "PERMIT", `{"redirect_url":"https://provider.example/b","permit_pdf_url":"https://provider.example/p.pdf"}`),
		"bad url":        runReportBody("valid-attempt", "r1", "PERMIT", `{"redirect_url":"http://insecure","permit_pdf_url":"https://provider.example/p.pdf","amount_paise":1}`),
		"secret url":     runReportBody("valid-attempt", "r1", "PERMIT", `{"redirect_url":"https://provider.example/b?token=x","permit_pdf_url":"https://provider.example/p.pdf","amount_paise":1}`),
		"log secret":     runReportBody("valid-attempt", "r1", "PERMIT", permitResult(1), runLogBody("e1", "token=abc")),
		"bad outcome":    runReportBody("valid-attempt", "r1", "DONE", permitResult(1)),
	} {
		recorder := e.send(t, apiRequest{method: http.MethodPost, path: path + "/report", cookie: gc, body: body})
		if recorder.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s: status = %d, body %s", name, recorder.Code, recorder.Body.String())
		}
	}
	malformed := e.send(t, apiRequest{method: http.MethodPost, path: path + "/report", cookie: gc,
		body: `{"attempt_id":"valid-attempt","report_id":"r1","expected_revision":1,"outcome":"FAILED","unknown":true,"logs":[]}`})
	expectStatus(t, malformed, http.StatusBadRequest)

	// A different agent cannot report even with the same attempt payload.
	other := seedStaff(t, e, "valid-other", "valid-other@example.com", model.RoleAgent, testPassword, nil)
	oc := e.signIn(t, other.ID)
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path + "/report", cookie: oc,
		body: runReportBody("valid-attempt", "r1", "FAILED", "")}), http.StatusNotFound, "not_found")
}

func TestBookingAgentReportRequestTooLarge(t *testing.T) {
	// The generic JSON cap rejects an oversized report before any write.
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "big-admin", "big-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "big-agent", "big-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	id := createBooking(t, e, ac, agent.ID).Booking.ID
	body := fmt.Sprintf(`{"attempt_id":"big","report_id":"big","expected_revision":1,"outcome":"FAILED","logs":[],"x":%q}`, strings.Repeat("a", 1<<20))
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings/" + id + "/report", cookie: ac, body: body}), http.StatusBadRequest)
}
