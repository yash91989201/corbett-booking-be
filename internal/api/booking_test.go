package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/model"
)

type createdBookingResult struct {
	Booking struct {
		ID         string `json:"id"`
		Passengers []struct {
			ID string `json:"id"`
		} `json:"passengers"`
		Settings struct {
			OTPPath             string `json:"otp_path"`
			EnsureOpenedMinutes *int   `json:"ensure_opened_minutes"`
		} `json:"settings"`
	} `json:"booking"`
}

func bookingBody(agentID string) string {
	return fmt.Sprintf(`{"name":"Trip","booking_type":"indian","agent_id":%q,"scheduled_at":"2030-01-01T10:00:00Z","settings":{"ensure_opened_minutes":15},"details":{"check_in":"2030-01-02","check_out":"2030-01-03","room_count":1,"stay_id":"fixture-stay","room_id":"fixture-room"},"pax_count":{"indian":1,"foreigner":0,"senior_citizen":0,"student":0,"children":0},"passengers":[{"position":1,"name":"Test Person","gender":"MALE","age":30,"pax_category":"indian","tourist_type":"INDIA_SAARC_OCI","nationality":"India","id_type":"AADHAAR","id_value":"123412341234"}]}`, agentID)
}

func createBooking(t *testing.T, e *apiEnvironment, cookie, agentID string) createdBookingResult {
	t.Helper()
	created := e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: cookie, body: bookingBody(agentID)})
	expectStatus(t, created, http.StatusCreated)
	return decodeBody[createdBookingResult](t, created)
}

// rawBookingRequest controls the CSRF header, session cookie and content type
// that apiEnvironment.send always fills in for write requests.
type rawBookingRequest struct {
	method      string
	path        string
	cookie      string
	body        string
	csrfCookie  string
	csrfHeader  string
	bearer      string
	contentType string
}

func sendRawBookingRequest(t *testing.T, e *apiEnvironment, in rawBookingRequest) *httptest.ResponseRecorder {
	t.Helper()
	var request *http.Request
	if in.body == "" {
		request = httptest.NewRequest(in.method, in.path, nil)
	} else {
		request = httptest.NewRequest(in.method, in.path, strings.NewReader(in.body))
		contentType := in.contentType
		if contentType == "" {
			contentType = "application/json"
		}
		request.Header.Set("Content-Type", contentType)
	}
	request.Header.Set("User-Agent", "goilerplate-test/1.0")
	if in.cookie != "" {
		request.AddCookie(&http.Cookie{Name: "session_token", Value: in.cookie})
	}
	if in.csrfCookie != "" {
		request.AddCookie(&http.Cookie{Name: "csrf_token", Value: in.csrfCookie})
	}
	if in.csrfHeader != "" {
		request.Header.Set("X-CSRF-Token", in.csrfHeader)
	}
	if in.bearer != "" {
		request.Header.Set("Authorization", "Bearer "+in.bearer)
	}
	recorder := httptest.NewRecorder()
	e.handler.ServeHTTP(recorder, request)
	return recorder
}

func bookingListContains(recorder *httptest.ResponseRecorder, id string) bool {
	var page struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &page); err != nil {
		return false
	}
	for _, item := range page.Items {
		if item.ID == id {
			return true
		}
	}
	return false
}

func TestBookingHTTP(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "booking-admin", "booking-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "booking-agent", "booking-agent@example.com", model.RoleAgent, testPassword, nil)
	other := seedStaff(t, e, "booking-other", "booking-other@example.com", model.RoleAgent, testPassword, nil)
	until := time.Now().Add(time.Hour)
	restricted := seedStaff(t, e, "booking-temp", "booking-temp@example.com", model.RoleAdmin, testPassword, &until)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	oc := e.signIn(t, other.ID)
	rc := e.signIn(t, restricted.ID)
	expectError(t, e.send(t, apiRequest{method: "GET", path: "/api/v1/bookings"}), 401, "unauthenticated")
	expectStatus(t, e.send(t, apiRequest{method: "GET", path: "/api/v1/bookings", cookie: rc}), 403)
	body := bookingBody(agent.ID)
	invalid := strings.Replace(body, agent.ID, "missing-agent", 1)
	expectStatus(t, e.send(t, apiRequest{method: "POST", path: "/api/v1/bookings", cookie: ac, body: invalid}), 422)
	created := e.send(t, apiRequest{method: "POST", path: "/api/v1/bookings", cookie: ac, body: body})
	expectStatus(t, created, 201)
	result := decodeBody[createdBookingResult](t, created)
	if strings.Contains(created.Body.String(), "1234") || len(result.Booking.Passengers) != 1 {
		t.Fatal("identity leaked or roster missing")
	}
	if result.Booking.Settings.OTPPath != string(model.OTPPathFresh) {
		t.Fatalf("default otp_path = %q, want fresh", result.Booking.Settings.OTPPath)
	}
	if result.Booking.Settings.EnsureOpenedMinutes == nil || *result.Booking.Settings.EnsureOpenedMinutes != 15 {
		t.Fatalf("ensure_opened_minutes = %v, want 15", result.Booking.Settings.EnsureOpenedMinutes)
	}
	if strings.Contains(created.Body.String(), "auto_trigger") {
		t.Fatalf("create response contains legacy trigger keys: %s", created.Body.String())
	}
	badPath := strings.Replace(bookingBody(agent.ID), `"settings":{"ensure_opened_minutes":15}`, `"settings":{"ensure_opened_minutes":15,"otp_path":"REUSE"}`, 1)
	expectFieldError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: badPath}), http.StatusUnprocessableEntity, "settings.otp_path")
	path := "/api/v1/bookings/" + result.Booking.ID
	expectStatus(t, e.send(t, apiRequest{method: "GET", path: path, cookie: oc}), 404)
	detail := e.send(t, apiRequest{method: "GET", path: path, cookie: gc})
	expectStatus(t, detail, 200)
	if detail.Header().Get("Cache-Control") != "no-store" || strings.Contains(detail.Body.String(), "1234") {
		t.Fatal("unsafe detail")
	}
	identityPath := path + "/passengers/" + result.Booking.Passengers[0].ID + "/identity"
	identity := e.send(t, apiRequest{method: "GET", path: identityPath, cookie: gc})
	expectStatus(t, identity, 200)
	identityBody := decodeBody[map[string]any](t, identity)
	if identity.Header().Get("Cache-Control") != "no-store" || len(identityBody) != 2 || identityBody["id_type"] != "AADHAAR" || identityBody["id_value"] != "123412341234" {
		t.Fatalf("identity: %s", identity.Body.String())
	}
	feedback := e.send(t, apiRequest{method: "PUT", path: path + "/feedback", cookie: gc, body: `{"agent_feedback":"hello"}`})
	expectStatus(t, feedback, 204)
	if feedback.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("feedback response is cacheable")
	}
	expectStatus(t, e.send(t, apiRequest{method: "PATCH", path: path, cookie: ac, body: `{"expected_revision":1,"name":"Changed"}`}), 200)
	after := e.send(t, apiRequest{method: "GET", path: path, cookie: gc})
	expectStatus(t, after, 200)
	if !strings.Contains(after.Body.String(), `"agent_feedback":"hello"`) {
		t.Fatal("configuration update lost feedback")
	}
	expectError(t, e.send(t, apiRequest{method: "PATCH", path: path, cookie: ac, body: `{"expected_revision":1,"name":"Stale"}`}), 409, "stale_revision")
	expectStatus(t, e.send(t, apiRequest{method: "PATCH", path: path, cookie: ac, body: `{"expected_revision":2,"agent_feedback":"forbidden"}`}), 400)
	expectStatus(t, e.send(t, apiRequest{method: "GET", path: "/api/v1/bookings/options", cookie: ac}), 200)
	type otpOptions struct {
		OTPPaths []string `json:"otp_paths"`
	}
	options := e.send(t, apiRequest{method: "GET", path: "/api/v1/bookings/options", cookie: ac})
	disabled := decodeBody[otpOptions](t, options)
	if len(disabled.OTPPaths) != 1 || disabled.OTPPaths[0] != "fresh" {
		t.Fatalf("unsupported otp_paths = %v", disabled.OTPPaths)
	}
	e.bookings.UseOTPReuse(true)
	approved := e.send(t, apiRequest{method: "GET", path: "/api/v1/bookings/options", cookie: ac})
	enabled := decodeBody[otpOptions](t, approved)
	if len(enabled.OTPPaths) != 2 || enabled.OTPPaths[0] != "fresh" || enabled.OTPPaths[1] != "reuse" {
		t.Fatalf("approved otp_paths = %v", enabled.OTPPaths)
	}
	expectStatus(t, e.send(t, apiRequest{method: "GET", path: "/api/v1/bookings", cookie: gc}), 200)
	deleted := e.send(t, apiRequest{method: "DELETE", path: path, cookie: ac})
	expectStatus(t, deleted, 204)
	if deleted.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("delete response is cacheable")
	}
}

func TestBookingHTTPWritesRequireCSRFAndCookieSession(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "csrf-admin", "csrf-admin@example.com", model.RoleAdmin, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	create := rawBookingRequest{method: http.MethodPost, path: "/api/v1/bookings", body: bookingBody(admin.ID)}

	missing := create
	missing.cookie = ac
	missing.csrfCookie = testCSRFToken
	expectError(t, sendRawBookingRequest(t, e, missing), http.StatusForbidden, "forbidden")

	wrong := missing
	wrong.csrfHeader = strings.Repeat("x", len(testCSRFToken))
	expectError(t, sendRawBookingRequest(t, e, wrong), http.StatusForbidden, "forbidden")

	bearer := create
	bearer.bearer = ac
	bearer.csrfCookie = testCSRFToken
	bearer.csrfHeader = testCSRFToken
	expectError(t, sendRawBookingRequest(t, e, bearer), http.StatusUnauthorized, "unauthenticated")
	expectError(t, sendRawBookingRequest(t, e, rawBookingRequest{method: http.MethodGet, path: "/api/v1/bookings", bearer: ac}), http.StatusUnauthorized, "unauthenticated")

	malformed := create
	malformed.cookie = ac
	malformed.csrfCookie = testCSRFToken
	malformed.csrfHeader = testCSRFToken
	malformed.body = `{"name":`
	expectError(t, sendRawBookingRequest(t, e, malformed), http.StatusBadRequest, "invalid_body")

	wrongType := malformed
	wrongType.body = `{}`
	wrongType.contentType = "text/plain"
	expectError(t, sendRawBookingRequest(t, e, wrongType), http.StatusUnsupportedMediaType, "unsupported_media_type")

	unknownSetting := malformed
	unknownSetting.body = strings.Replace(bookingBody(admin.ID), `"settings":{"ensure_opened_minutes":15}`, `"settings":{"otp":"123456"}`, 1)
	expectError(t, sendRawBookingRequest(t, e, unknownSetting), http.StatusBadRequest, "invalid_body")
}

func TestBookingHTTPRoleAndAssignmentAccess(t *testing.T) {
	e := newAPIEnvironment(t)
	superAdmin := seedStaff(t, e, "role-super", "role-super@example.com", model.RoleSuperAdmin, testPassword, nil)
	adminA := seedStaff(t, e, "role-admin-a", "role-admin-a@example.com", model.RoleAdmin, testPassword, nil)
	adminB := seedStaff(t, e, "role-admin-b", "role-admin-b@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "role-agent", "role-agent@example.com", model.RoleAgent, testPassword, nil)
	other := seedStaff(t, e, "role-other", "role-other@example.com", model.RoleAgent, testPassword, nil)
	sc := e.signIn(t, superAdmin.ID)
	ac := e.signIn(t, adminA.ID)
	bc := e.signIn(t, adminB.ID)
	gc := e.signIn(t, agent.ID)
	oc := e.signIn(t, other.ID)
	booking := createBooking(t, e, ac, agent.ID)
	path := "/api/v1/bookings/" + booking.Booking.ID
	identityPath := path + "/passengers/" + booking.Booking.Passengers[0].ID + "/identity"

	for _, request := range []apiRequest{
		{method: http.MethodGet, path: "/api/v1/bookings", cookie: sc},
		{method: http.MethodGet, path: "/api/v1/bookings/options", cookie: sc},
		{method: http.MethodGet, path: path, cookie: sc},
		{method: http.MethodPost, path: "/api/v1/bookings", cookie: sc, body: bookingBody(agent.ID)},
	} {
		expectError(t, e.send(t, request), http.StatusForbidden, "forbidden")
	}

	for _, cookie := range []string{ac, bc} {
		expectStatus(t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: cookie}), http.StatusOK)
	}
	updated := e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: bc, body: `{"expected_revision":1,"name":"Renamed by second admin"}`})
	expectStatus(t, updated, http.StatusOK)

	for _, cookie := range []string{ac, bc, gc} {
		identity := e.send(t, apiRequest{method: http.MethodGet, path: identityPath, cookie: cookie})
		expectStatus(t, identity, http.StatusOK)
		value := decodeBody[map[string]any](t, identity)
		if len(value) != 2 || value["id_type"] != "AADHAAR" || value["id_value"] != "123412341234" {
			t.Fatalf("identity = %s", identity.Body.String())
		}
	}
	expectError(t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: oc}), http.StatusNotFound, "not_found")
	expectError(t, e.send(t, apiRequest{method: http.MethodGet, path: identityPath, cookie: oc}), http.StatusNotFound, "not_found")
	expectError(t, e.send(t, apiRequest{method: http.MethodPut, path: path + "/feedback", cookie: oc, body: `{"agent_feedback":"not mine"}`}), http.StatusNotFound, "not_found")
	expectError(t, e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: oc, body: `{"expected_revision":2,"name":"Not allowed"}`}), http.StatusForbidden, "forbidden")

	for _, cookie := range []string{ac, bc} {
		listed := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings", cookie: cookie})
		expectStatus(t, listed, http.StatusOK)
		if !bookingListContains(listed, booking.Booking.ID) {
			t.Fatalf("admin list omitted the booking: %s", listed.Body.String())
		}
	}
	otherList := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings", cookie: oc})
	expectStatus(t, otherList, http.StatusOK)
	if bookingListContains(otherList, booking.Booking.ID) {
		t.Fatalf("unassigned agent saw the booking: %s", otherList.Body.String())
	}
}

func TestBookingHTTPFeedbackEditClearAndStartedStatus(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "feedback-admin", "feedback-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "feedback-agent", "feedback-agent@example.com", model.RoleAgent, testPassword, nil)
	other := seedStaff(t, e, "feedback-other", "feedback-other@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	oc := e.signIn(t, other.ID)
	booking := createBooking(t, e, ac, agent.ID)
	path := "/api/v1/bookings/" + booking.Booking.ID

	edited := e.send(t, apiRequest{method: http.MethodPut, path: path + "/feedback", cookie: gc, body: `{"agent_feedback":"hello"}`})
	expectStatus(t, edited, http.StatusNoContent)
	if edited.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("feedback edit response is cacheable")
	}
	detail := e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: ac})
	expectStatus(t, detail, http.StatusOK)
	if !strings.Contains(detail.Body.String(), `"agent_feedback":"hello"`) {
		t.Fatalf("feedback was not saved: %s", detail.Body.String())
	}

	expectStatus(t, e.send(t, apiRequest{method: http.MethodPut, path: path + "/feedback", cookie: gc, body: `{"agent_feedback":"changed","name":"Changed"}`}), http.StatusBadRequest)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPut, path: path + "/feedback", cookie: gc, body: `{"agent_feedback":"` + strings.Repeat("x", 2001) + `"}`}), http.StatusUnprocessableEntity)
	detail = e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: ac})
	if !strings.Contains(detail.Body.String(), `"agent_feedback":"hello"`) {
		t.Fatalf("rejected feedback changed the booking: %s", detail.Body.String())
	}

	cleared := e.send(t, apiRequest{method: http.MethodPut, path: path + "/feedback", cookie: gc, body: `{"agent_feedback":null}`})
	expectStatus(t, cleared, http.StatusNoContent)
	if cleared.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("feedback clear response is cacheable")
	}
	detail = e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: ac})
	if !strings.Contains(detail.Body.String(), `"agent_feedback":null`) {
		t.Fatalf("feedback was not cleared: %s", detail.Body.String())
	}
	expectError(t, e.send(t, apiRequest{method: http.MethodPut, path: path + "/feedback", cookie: ac, body: `{"agent_feedback":"admin"}`}), http.StatusForbidden, "forbidden")
	expectError(t, e.send(t, apiRequest{method: http.MethodPut, path: path + "/feedback", cookie: oc, body: `{"agent_feedback":"other"}`}), http.StatusNotFound, "not_found")

	if _, err := e.database.Exec(`UPDATE bookings SET status = $1 WHERE id = $2`, model.BookingStatusStarted, booking.Booking.ID); err != nil {
		t.Fatal(err)
	}
	expectError(t, e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac, body: `{"expected_revision":1,"name":"Too late"}`}), http.StatusConflict, "booking_started")
	deleted := e.send(t, apiRequest{method: http.MethodDelete, path: path, cookie: ac})
	expectError(t, deleted, http.StatusConflict, "booking_started")
}

func TestBookingHTTPSummaryRedaction(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "redaction-admin", "redaction-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "redaction-agent", "redaction-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	booking := createBooking(t, e, ac, agent.ID)
	path := "/api/v1/bookings/" + booking.Booking.ID
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPut, path: path + "/feedback", cookie: gc, body: `{"agent_feedback":"secret note"}`}), http.StatusNoContent)

	for _, caller := range []struct {
		name   string
		cookie string
		admin  bool
	}{
		{name: "admin", cookie: ac, admin: true},
		{name: "agent", cookie: gc},
	} {
		t.Run(caller.name, func(t *testing.T) {
			listed := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings", cookie: caller.cookie})
			expectStatus(t, listed, http.StatusOK)
			if listed.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("list response is cacheable")
			}
			var page struct {
				Items []map[string]any `json:"items"`
			}
			if err := json.Unmarshal(listed.Body.Bytes(), &page); err != nil {
				t.Fatalf("decode list: %v", err)
			}
			want := map[string]bool{"id": true, "name": true, "agent_id": true, "status": true, "kind": true, "booking_type": true, "scheduled_at": true}
			if caller.admin {
				want["config_revision"] = true
			}
			found := false
			for _, item := range page.Items {
				if item["id"] != booking.Booking.ID {
					continue
				}
				found = true
				if len(item) != len(want) {
					t.Fatalf("summary fields = %v, want %v", item, want)
				}
				for key := range item {
					if !want[key] {
						t.Fatalf("summary leaked field %q: %s", key, listed.Body.String())
					}
				}
			}
			if !found {
				t.Fatalf("booking missing from list: %s", listed.Body.String())
			}
			for _, needle := range []string{"1234", "secret note", "passengers", "id_value", "id_type", "feedback", "settings", "whatsapp_number", "created_by"} {
				if strings.Contains(listed.Body.String(), needle) {
					t.Fatalf("list leaked %q: %s", needle, listed.Body.String())
				}
			}
		})
	}
}

func TestBookingHTTPBookingType(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "type-admin", "type-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "type-agent", "type-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)

	type bookingTypeDetail struct {
		Booking struct {
			ID          string  `json:"id"`
			BookingType *string `json:"booking_type"`
			Revision    int64   `json:"config_revision"`
			PaxCount    struct {
				Indian int `json:"indian"`
			} `json:"pax_count"`
		} `json:"booking"`
	}
	body := bookingBody(agent.ID)

	missing := strings.Replace(body, `"booking_type":"indian",`, "", 1)
	detail := expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: missing}), http.StatusUnprocessableEntity, "validation_failed")
	if detail.Fields["booking_type"] == "" {
		t.Fatalf("missing booking_type fields = %v, want booking_type", detail.Fields)
	}
	invalid := strings.Replace(body, `"booking_type":"indian"`, `"booking_type":"INDIAN"`, 1)
	detail = expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: invalid}), http.StatusUnprocessableEntity, "validation_failed")
	if detail.Fields["booking_type"] == "" {
		t.Fatalf("invalid booking_type fields = %v, want booking_type", detail.Fields)
	}

	// A foreigner booking type is independent of the Indian passenger roster.
	foreignerBody := strings.Replace(body, `"booking_type":"indian"`, `"booking_type":"foreigner"`, 1)
	created := e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: foreignerBody})
	expectStatus(t, created, http.StatusCreated)
	createdDetail := decodeBody[bookingTypeDetail](t, created)
	if createdDetail.Booking.BookingType == nil || *createdDetail.Booking.BookingType != "foreigner" {
		t.Fatalf("created booking_type = %v, want foreigner: %s", createdDetail.Booking.BookingType, created.Body.String())
	}
	if createdDetail.Booking.PaxCount.Indian != 1 {
		t.Fatalf("pax_count.indian = %d, want 1", createdDetail.Booking.PaxCount.Indian)
	}

	// A legacy booking has no stored type; a name-only patch leaves it null.
	if _, err := e.database.Exec(`INSERT INTO bookings (id, name, agent_id, created_by_admin_id, scheduled_at)
		VALUES ('legacy-type-booking', 'Legacy', $1, $2, '2030-01-01T10:00:00Z')`, agent.ID, admin.ID); err != nil {
		t.Fatalf("insert legacy booking: %v", err)
	}
	if _, err := e.database.Exec(`INSERT INTO booking_details (booking_id, check_in, check_out, room_count, room_id)
		VALUES ('legacy-type-booking', '2030-01-02', '2030-01-03', 1, 'fixture-room')`); err != nil {
		t.Fatalf("insert legacy details: %v", err)
	}
	legacyPath := "/api/v1/bookings/legacy-type-booking"
	renamed := e.send(t, apiRequest{method: http.MethodPatch, path: legacyPath, cookie: ac, body: `{"expected_revision":1,"name":"Legacy Renamed"}`})
	expectStatus(t, renamed, http.StatusOK)
	if got := decodeBody[bookingTypeDetail](t, renamed); got.Booking.BookingType != nil {
		t.Fatalf("legacy booking_type after patch = %v, want null: %s", got.Booking.BookingType, renamed.Body.String())
	}

	// Changing the type on an Indian booking is revisioned and attributed.
	indianBooking := createBooking(t, e, ac, agent.ID)
	path := "/api/v1/bookings/" + indianBooking.Booking.ID
	detail = expectError(t, e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac, body: `{"expected_revision":1,"booking_type":null}`}), http.StatusUnprocessableEntity, "validation_failed")
	if detail.Fields["booking_type"] == "" {
		t.Fatalf("null booking_type fields = %v, want booking_type", detail.Fields)
	}
	patched := e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac, body: `{"expected_revision":1,"booking_type":"foreigner"}`})
	expectStatus(t, patched, http.StatusOK)
	if got := decodeBody[bookingTypeDetail](t, patched); got.Booking.BookingType == nil || *got.Booking.BookingType != "foreigner" || got.Booking.Revision != 2 {
		t.Fatalf("patched booking = %+v, want foreigner at revision 2", got.Booking)
	}
	page := decodeChangePage(t, getChangeHistory(t, e, ac, indianBooking.Booking.ID, ""))
	entries := changeEntriesForField(page, "booking_type")
	if len(entries) != 1 || entries[0].Operation != "update" {
		t.Fatalf("booking_type changes = %+v, want one update", entries)
	}

	// Agents cannot change the type, and the stored value is kept.
	expectError(t, e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: gc, body: `{"expected_revision":2,"booking_type":"indian"}`}), http.StatusForbidden, "forbidden")
	after := e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: gc})
	expectStatus(t, after, http.StatusOK)
	if got := decodeBody[bookingTypeDetail](t, after); got.Booking.BookingType == nil || *got.Booking.BookingType != "foreigner" {
		t.Fatalf("booking_type after agent patch = %v, want foreigner", got.Booking.BookingType)
	}
}

func TestBookingHTTPRequiresIdentityOnCreate(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "identity-admin", "identity-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "identity-agent", "identity-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)

	missing := strings.Replace(bookingBody(agent.ID), `"id_value":"123412341234"`, `"id_value":""`, 1)
	detail := expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: missing}), http.StatusUnprocessableEntity, "validation_failed")
	if detail.Fields["passengers[0].id_value"] == "" {
		t.Fatalf("fields = %v, want passengers[0].id_value", detail.Fields)
	}

	created := createBooking(t, e, ac, agent.ID)
	path := "/api/v1/bookings/" + created.Booking.ID
	roster := fmt.Sprintf(`{"expected_revision":1,"pax_count":{"indian":1,"foreigner":0,"senior_citizen":0,"student":0,"children":0},"passengers":[{"id":%q,"position":1,"name":"Test Person","gender":"MALE","age":30,"pax_category":"indian","tourist_type":"INDIA_SAARC_OCI","nationality":"India","id_type":"AADHAAR","id_value":""}]}`, created.Booking.Passengers[0].ID)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac, body: roster}), http.StatusOK)

	identity := e.send(t, apiRequest{method: http.MethodGet, path: path + "/passengers/" + created.Booking.Passengers[0].ID + "/identity", cookie: ac})
	expectStatus(t, identity, http.StatusOK)
	if value := decodeBody[map[string]any](t, identity); value["id_value"] != "123412341234" {
		t.Fatalf("identity after blank roster value = %s", identity.Body.String())
	}
}

func TestBookingHTTPTimingLeads(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "timing-admin", "timing-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "timing-agent", "timing-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)

	missingEnsure := strings.Replace(bookingBody(agent.ID), `"settings":{"ensure_opened_minutes":15}`, `"settings":{}`, 1)
	expectFieldError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: missingEnsure}), http.StatusUnprocessableEntity, "settings.ensure_opened_minutes")

	for _, field := range []string{"auto_trigger_start_at", "auto_trigger_end_at"} {
		legacy := strings.Replace(bookingBody(agent.ID), `"ensure_opened_minutes":15`, fmt.Sprintf(`"ensure_opened_minutes":15,%q:"2030-01-01T09:00:00Z"`, field), 1)
		expectFieldError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: legacy}), http.StatusUnprocessableEntity, "settings."+field)
	}

	created := createBooking(t, e, ac, agent.ID)
	path := "/api/v1/bookings/" + created.Booking.ID
	for _, field := range []string{"auto_trigger_start_at", "auto_trigger_end_at"} {
		body := fmt.Sprintf(`{"expected_revision":1,"settings":{%q:"2030-01-01T09:00:00Z","ensure_opened_minutes":15}}`, field)
		expectFieldError(t, e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac, body: body}), http.StatusUnprocessableEntity, "settings."+field)
	}
	// An update may omit the ensure lead: a settings patch replaces the stored
	// values, so the lead becomes unset and legacy rows stay editable.
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac, body: `{"expected_revision":1,"settings":{"booking_alert_minutes":5}}`}), http.StatusOK)
}
