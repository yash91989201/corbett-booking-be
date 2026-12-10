package api_test

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/yash91989201/corbett-booking-be/internal/model"
)

type testRunResult struct {
	Booking struct {
		ID             string  `json:"id"`
		Kind           string  `json:"kind"`
		Status         string  `json:"status"`
		AgentID        *string `json:"agent_id"`
		ScheduledAt    string  `json:"scheduled_at"`
		ConfigRevision int64   `json:"config_revision"`
		Settings       struct {
			EnsureOpenedMinutes *int `json:"ensure_opened_minutes"`
		} `json:"settings"`
		Passengers []struct {
			ID        string `json:"id"`
			Documents struct {
				Front bool `json:"front"`
				Back  bool `json:"back"`
			} `json:"documents"`
		} `json:"passengers"`
	} `json:"booking"`
}

func bookingTestBody(agentID, scheduledAt, checkIn, checkOut string) string {
	body := `{"expected_revision":1,"scheduled_at":"` + scheduledAt + `","check_in":"` + checkIn + `","check_out":"` + checkOut + `"`
	if agentID != "" {
		body += `,"agent_id":"` + agentID + `"`
	}
	return body + `}`
}

func TestBookingCreateTestHTTP(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "test-admin", "test-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "test-agent", "test-agent@example.com", model.RoleAgent, testPassword, nil)
	other := seedStaff(t, e, "test-other", "test-other@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	oc := e.signIn(t, other.ID)
	source := createBooking(t, e, ac, agent.ID)
	path := "/api/v1/bookings/" + source.Booking.ID + "/test"

	created := e.send(t, apiRequest{method: http.MethodPost, path: path, cookie: ac,
		body: bookingTestBody(other.ID, "2030-01-01T09:00:00Z", "2029-12-30", "2029-12-31")})
	expectStatus(t, created, http.StatusCreated)
	if created.Header().Get("Location") == "" || created.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("headers = %v", created.Header())
	}
	test := decodeBody[testRunResult](t, created).Booking
	if test.ID == source.Booking.ID || test.Kind != "TEST" || test.Status != "CREATED" ||
		test.AgentID == nil || *test.AgentID != other.ID || test.ConfigRevision != 1 {
		t.Fatalf("created test = %+v", test)
	}
	if test.Settings.EnsureOpenedMinutes == nil || *test.Settings.EnsureOpenedMinutes != 15 {
		t.Fatalf("copied ensure_opened_minutes = %v, want 15", test.Settings.EnsureOpenedMinutes)
	}

	sourceDetail := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + source.Booking.ID, cookie: ac})
	expectStatus(t, sourceDetail, http.StatusOK)
	if !bytes.Contains(sourceDetail.Body.Bytes(), []byte(`"kind":"REAL"`)) {
		t.Fatalf("source detail = %s", sourceDetail.Body.String())
	}
	if !bookingListContains(e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings", cookie: oc}), test.ID) {
		t.Fatal("assigned agent cannot see the test booking")
	}

	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path, cookie: ac,
		body: `{"expected_revision":2,"scheduled_at":"2030-01-01T09:00:00Z","check_in":"2029-12-30","check_out":"2029-12-31"}`}), http.StatusConflict, "stale_revision")
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path, cookie: gc,
		body: bookingTestBody("", "2030-01-01T09:00:00Z", "2029-12-30", "2029-12-31")}), http.StatusForbidden, "forbidden")
	testPath := "/api/v1/bookings/" + test.ID + "/test"
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: testPath, cookie: ac,
		body: bookingTestBody("", "2030-01-01T09:00:00Z", "2029-12-30", "2029-12-31")}), http.StatusConflict, "invalid_test_source")

	for _, next := range []struct {
		at, checkIn, checkOut string
	}{
		{"2030-01-01T08:00:00Z", "2029-12-28", "2029-12-29"},
		{"2030-01-01T07:00:00Z", "2029-12-26", "2029-12-27"},
	} {
		recorder := e.send(t, apiRequest{method: http.MethodPost, path: path, cookie: ac,
			body: bookingTestBody("", next.at, next.checkIn, next.checkOut)})
		expectStatus(t, recorder, http.StatusCreated)
	}
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: path, cookie: ac,
		body: bookingTestBody("", "2030-01-01T06:00:00Z", "2029-12-24", "2029-12-25")}), http.StatusConflict, "test_limit_reached")

	unassigned := createBooking(t, e, ac, agent.ID)
	if _, err := e.database.Exec(`UPDATE bookings SET agent_id = NULL WHERE id = $1`, unassigned.Booking.ID); err != nil {
		t.Fatalf("clear agent: %v", err)
	}
	expectFieldError(t, e.send(t, apiRequest{method: http.MethodPost,
		path: "/api/v1/bookings/" + unassigned.Booking.ID + "/test", cookie: ac,
		body: bookingTestBody("", "2030-01-01T09:00:00Z", "2029-12-30", "2029-12-31")}),
		http.StatusUnprocessableEntity, "agent_id")
}

func TestBookingCreateTestCopiesDocumentsAndGuardsSource(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "test-doc-admin", "test-doc-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "test-doc-agent", "test-doc-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	image := testPNG(t, 41)
	body, contentType := multipartBody(t, bookingBody(agent.ID), []multipartFile{
		{name: "passengers[1].documents.front", mediaType: "image/png", data: image},
	})
	source := decodeBody[createDocumentResult](t, sendMultipartCreate(t, e, ac, body, contentType))
	sourcePath := "/api/v1/bookings/" + source.Booking.ID
	passengerID := source.Booking.Passengers[0].ID

	created := e.send(t, apiRequest{method: http.MethodPost, path: sourcePath + "/test", cookie: ac,
		body: bookingTestBody("", "2030-01-01T09:00:00Z", "2029-12-30", "2029-12-31")})
	expectStatus(t, created, http.StatusCreated)
	test := decodeBody[testRunResult](t, created).Booking
	if len(test.Passengers) != 1 || !test.Passengers[0].Documents.Front || test.Passengers[0].ID == passengerID {
		t.Fatalf("copied passengers = %+v", test.Passengers)
	}
	copied := e.send(t, apiRequest{method: http.MethodGet,
		path: documentPath(test.ID, test.Passengers[0].ID, "FRONT"), cookie: gc})
	expectStatus(t, copied, http.StatusOK)
	if !bytes.Equal(copied.Body.Bytes(), image) {
		t.Fatal("copied document bytes differ")
	}

	// A source document change bumps the revision, so a stale copy is refused.
	replaced := sendRawBookingRequest(t, e, rawBookingRequest{
		method: http.MethodPut, path: documentPath(source.Booking.ID, passengerID, "FRONT"),
		cookie: ac, csrfCookie: testCSRFToken, csrfHeader: testCSRFToken,
		contentType: "image/png", body: string(testPNG(t, 42)),
	})
	expectStatus(t, replaced, http.StatusNoContent)
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: sourcePath + "/test", cookie: ac,
		body: bookingTestBody("", "2030-01-01T09:00:00Z", "2029-12-30", "2029-12-31")}),
		http.StatusConflict, "stale_revision")

	expectError(t, e.send(t, apiRequest{method: http.MethodDelete, path: sourcePath, cookie: ac}),
		http.StatusConflict, "booking_has_tests")
	expectStatus(t, e.send(t, apiRequest{method: http.MethodDelete, path: "/api/v1/bookings/" + test.ID, cookie: ac}), http.StatusNoContent)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodDelete, path: sourcePath, cookie: ac}), http.StatusNoContent)
}
