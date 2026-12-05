package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/api"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/testutil"
)

func seedStaff(t *testing.T, environment *apiEnvironment, id, email, role, password string, tempUntil *time.Time) *model.User {
	t.Helper()
	fixture := testutil.SeedUser(t, environment.database, testutil.UserOptions{
		ID: id, Email: email, Name: id, Role: role, Password: password,
		Verified: true, TemporaryPasswordUntil: tempUntil, WhatsAppNumber: "+919876543210",
	})
	return fixture.User
}

func signInStaff(t *testing.T, environment *apiEnvironment, email, password string) *http.Cookie {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password?session=cookie", strings.NewReader(
		`{"email":"`+email+`","password":"`+password+`"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(&http.Cookie{Name: "csrf_token", Value: testCSRFToken})
	request.Header.Set("X-CSRF-Token", testCSRFToken)
	recorder := httptest.NewRecorder()
	environment.handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("staff sign-in status = %d, body %s", recorder.Code, recorder.Body.String())
	}
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == "session_token" && cookie.Value != "" {
			return cookie
		}
	}
	t.Fatal("staff sign-in set no session cookie")
	return nil
}

func TestStaffRoleScopedManagement(t *testing.T) {
	environment := newAPIEnvironment(t)
	admin := seedStaff(t, environment, "staff-admin", "admin@example.com", model.RoleAdmin, testPassword, nil)
	superAdmin := seedStaff(t, environment, "staff-super", "super@example.com", model.RoleSuperAdmin, testPassword, nil)
	adminCookie := environment.signIn(t, admin.ID)
	superCookie := environment.signIn(t, superAdmin.ID)

	created := environment.send(t, apiRequest{
		method: http.MethodPost, path: "/api/v1/agents", cookie: adminCookie,
		body: `{"name":"Agent One","email":"agent@example.com","password":"` + testPassword + `","whatsapp_number":"+91 98765-43210"}`,
	})
	expectStatus(t, created, http.StatusCreated)
	account := decodeBody[api.StaffAccountResponse](t, created).Account
	if account.Role != model.RoleAgent || account.WhatsAppNumber == nil || *account.WhatsAppNumber != "+919876543210" || !account.MustChangePassword {
		t.Fatalf("created account = %#v", account)
	}

	listed := environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/agents", cookie: adminCookie})
	expectStatus(t, listed, http.StatusOK)
	if items := decodeBody[api.StaffListResponse](t, listed).Items; len(items) != 1 || items[0].ID != account.ID {
		t.Fatalf("agents = %#v", items)
	}

	expectError(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/admins", cookie: adminCookie}), http.StatusForbidden, "forbidden")
	expectError(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/agents", cookie: superCookie}), http.StatusForbidden, "forbidden")
	expectError(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/agents/" + admin.ID, cookie: adminCookie}), http.StatusNotFound, "not_found")
	expectStatus(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/admins/" + admin.ID, cookie: superCookie}), http.StatusOK)

	updated := environment.send(t, apiRequest{
		method: http.MethodPatch, path: "/api/v1/agents/" + account.ID, cookie: adminCookie,
		body: `{"name":"Agent Renamed","whatsapp_number":"+14155552671"}`,
	})
	expectStatus(t, updated, http.StatusOK)
	renamed := decodeBody[api.StaffAccountResponse](t, updated).Account
	if renamed.Name != "Agent Renamed" || *renamed.WhatsAppNumber != "+14155552671" {
		t.Fatalf("updated account = %#v", renamed)
	}
}

func TestStaffSignInAndBearerRules(t *testing.T) {
	environment := newAPIEnvironment(t)
	admin := seedStaff(t, environment, "cookie-admin", "cookie@example.com", model.RoleAdmin, testPassword, nil)
	token := environment.signIn(t, admin.ID)

	signIn := environment.send(t, apiRequest{
		method: http.MethodPost, path: "/api/v1/auth/password",
		body: `{"email":"cookie@example.com","password":"` + testPassword + `"}`,
	})
	expectStatus(t, signIn, http.StatusOK)
	var cookieSet bool
	for _, cookie := range signIn.Result().Cookies() {
		if cookie.Name == "session_token" && cookie.HttpOnly && cookie.Value != "" {
			cookieSet = true
		}
	}
	if !cookieSet {
		t.Fatalf("sign-in did not set the HttpOnly cookie: %#v", signIn.Result().Cookies())
	}
	if strings.Contains(signIn.Body.String(), `"token"`) {
		t.Fatalf("sign-in leaked a token: %s", signIn.Body.String())
	}

	noCSRF := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password", strings.NewReader(
		`{"email":"cookie@example.com","password":"`+testPassword+`"}`,
	))
	noCSRF.Header.Set("Content-Type", "application/json")
	noCSRFRecorder := httptest.NewRecorder()
	environment.handler.ServeHTTP(noCSRFRecorder, noCSRF)
	expectError(t, noCSRFRecorder, http.StatusForbidden, "forbidden")

	expectError(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/account", bearer: token}), http.StatusUnauthorized, "unauthenticated")
	expectError(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/agents", bearer: token}), http.StatusUnauthorized, "unauthenticated")
}

func TestTemporaryPasswordRestrictedSessionAndReplacement(t *testing.T) {
	environment := newAPIEnvironment(t)
	admin := seedStaff(t, environment, "temp-admin", "temp-admin@example.com", model.RoleAdmin, testPassword, nil)
	adminCookie := environment.signIn(t, admin.ID)
	created := environment.send(t, apiRequest{
		method: http.MethodPost, path: "/api/v1/agents", cookie: adminCookie,
		body: `{"name":"Temp Agent","email":"temp-agent@example.com","password":"` + testPassword + `","whatsapp_number":"+919876543210"}`,
	})
	expectStatus(t, created, http.StatusCreated)
	agent := decodeBody[api.StaffAccountResponse](t, created).Account

	restricted := signInStaff(t, environment, agent.Email, testPassword)
	account := environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/account", cookie: restricted.Value})
	expectStatus(t, account, http.StatusOK)
	body := decodeBody[map[string]any](t, account)
	if body["user"].(map[string]any)["must_change_password"] != true {
		t.Fatalf("account = %s", account.Body.String())
	}
	expectError(t, environment.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/account/name", cookie: restricted.Value, body: `{"name":"Nope"}`}), http.StatusForbidden, "password_change_required")

	changed := environment.send(t, apiRequest{
		method: http.MethodPost, path: "/api/v1/account/password", cookie: restricted.Value,
		body: `{"current_password":"` + testPassword + `","new_password":"a completely different passphrase"}`,
	})
	expectStatus(t, changed, http.StatusOK)
	var fresh *http.Cookie
	for _, cookie := range changed.Result().Cookies() {
		if cookie.Name == "session_token" {
			fresh = cookie
		}
	}
	if fresh == nil || fresh.Value == restricted.Value {
		t.Fatalf("password change cookies = %#v", changed.Result().Cookies())
	}
	expectError(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/account", cookie: restricted.Value}), http.StatusUnauthorized, "unauthenticated")
	expectStatus(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/account", cookie: fresh.Value}), http.StatusOK)
	expectError(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/agents", cookie: fresh.Value}), http.StatusForbidden, "forbidden")

	expired := time.Now().Add(-time.Minute)
	seedStaff(t, environment, "expired-agent", "expired@example.com", model.RoleAgent, testPassword, &expired)
	expiredSignIn := environment.send(t, apiRequest{
		method: http.MethodPost, path: "/api/v1/auth/password?session=cookie",
		body: `{"email":"expired@example.com","password":"` + testPassword + `"}`,
	})
	expectError(t, expiredSignIn, http.StatusUnauthorized, "temporary_password_expired")
}

func TestManagerResetAndEmailChangeRevokeSessions(t *testing.T) {
	environment := newAPIEnvironment(t)
	admin := seedStaff(t, environment, "reset-admin", "reset-admin@example.com", model.RoleAdmin, testPassword, nil)
	adminCookie := environment.signIn(t, admin.ID)
	created := environment.send(t, apiRequest{
		method: http.MethodPost, path: "/api/v1/agents", cookie: adminCookie,
		body: `{"name":"Reset Agent","email":"reset@example.com","password":"` + testPassword + `","whatsapp_number":"+919876543210"}`,
	})
	expectStatus(t, created, http.StatusCreated)
	agent := decodeBody[api.StaffAccountResponse](t, created).Account

	first := signInStaff(t, environment, "reset@example.com", testPassword)
	changed := environment.send(t, apiRequest{
		method: http.MethodPost, path: "/api/v1/agents/" + agent.ID + "/temporary-password", cookie: adminCookie,
		body: `{"password":"another temporary credential"}`,
	})
	expectStatus(t, changed, http.StatusNoContent)
	expectError(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/account", cookie: first.Value}), http.StatusUnauthorized, "unauthenticated")
	expectError(t, environment.send(t, apiRequest{
		method: http.MethodPost, path: "/api/v1/auth/password?session=cookie",
		body: `{"email":"reset@example.com","password":"` + testPassword + `"}`,
	}), http.StatusUnauthorized, "invalid_credentials")

	second := signInStaff(t, environment, "reset@example.com", "another temporary credential")
	emailChange := environment.send(t, apiRequest{
		method: http.MethodPatch, path: "/api/v1/agents/" + agent.ID, cookie: adminCookie,
		body: `{"email":"renamed@example.com","password":"a third temporary credential"}`,
	})
	expectStatus(t, emailChange, http.StatusOK)
	expectError(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/account", cookie: second.Value}), http.StatusUnauthorized, "unauthenticated")
	expectError(t, environment.send(t, apiRequest{
		method: http.MethodPost, path: "/api/v1/auth/password?session=cookie",
		body: `{"email":"reset@example.com","password":"another temporary credential"}`,
	}), http.StatusUnauthorized, "invalid_credentials")
	signInStaff(t, environment, "renamed@example.com", "a third temporary credential")

	testutil.SeedUser(t, environment.database, testutil.UserOptions{ID: "duplicate", Email: "duplicate@example.com"})
	rejected := environment.send(t, apiRequest{
		method: http.MethodPatch, path: "/api/v1/agents/" + agent.ID, cookie: adminCookie,
		body: `{"email":"duplicate@example.com","password":"a fourth temporary credential"}`,
	})
	expectError(t, rejected, http.StatusConflict, "email_taken")
	if found, err := environment.accounts.Get(admin, model.RoleAgent, agent.ID); err != nil || found.Email != "renamed@example.com" {
		t.Fatalf("email after rejected change = %#v, %v", found, err)
	}
}

func TestPermanentStaffDeletion(t *testing.T) {
	environment := newAPIEnvironment(t)
	admin := seedStaff(t, environment, "delete-admin", "delete-admin@example.com", model.RoleAdmin, testPassword, nil)
	adminCookie := environment.signIn(t, admin.ID)
	created := environment.send(t, apiRequest{
		method: http.MethodPost, path: "/api/v1/agents", cookie: adminCookie,
		body: `{"name":"Delete Agent","email":"delete@example.com","password":"` + testPassword + `","whatsapp_number":"+919876543210"}`,
	})
	expectStatus(t, created, http.StatusCreated)
	agent := decodeBody[api.StaffAccountResponse](t, created).Account
	agentCookie := signInStaff(t, environment, agent.Email, testPassword)

	deleted := environment.send(t, apiRequest{method: http.MethodDelete, path: "/api/v1/agents/" + agent.ID, cookie: adminCookie})
	expectStatus(t, deleted, http.StatusNoContent)
	expectError(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/agents/" + agent.ID, cookie: adminCookie}), http.StatusNotFound, "not_found")
	expectError(t, environment.send(t, apiRequest{method: http.MethodDelete, path: "/api/v1/agents/" + agent.ID, cookie: adminCookie}), http.StatusNotFound, "not_found")
	expectError(t, environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/account", cookie: agentCookie.Value}), http.StatusUnauthorized, "unauthenticated")
	expectError(t, environment.send(t, apiRequest{
		method: http.MethodPost, path: "/api/v1/auth/password?session=cookie",
		body: `{"email":"delete@example.com","password":"` + testPassword + `"}`,
	}), http.StatusUnauthorized, "invalid_credentials")
	expectError(t, environment.send(t, apiRequest{method: http.MethodDelete, path: "/api/v1/agents/" + admin.ID, cookie: adminCookie}), http.StatusNotFound, "not_found")

	var auditCount int
	if err := environment.database.Get(&auditCount, `SELECT COUNT(*) FROM admin_audit_events WHERE action = 'account.deleted' AND target_id = $1 AND metadata LIKE '%delete@example.com%'`, agent.ID); err != nil {
		t.Fatalf("query deletion audit: %v", err)
	}
	if auditCount != 1 {
		t.Fatalf("deletion audit rows = %d, want 1", auditCount)
	}
}

func TestRetiredPublicAndAlternateAuthRoutesAreNotFound(t *testing.T) {
	environment := newAPIEnvironment(t)
	agent := seedStaff(t, environment, "legacy-agent", "legacy@example.com", model.RoleAgent, testPassword, nil)
	cookie := environment.signIn(t, agent.ID)

	for _, request := range []apiRequest{
		{method: http.MethodPost, path: "/api/v1/auth/magic-link", body: `{"email":"legacy@example.com"}`},
		{method: http.MethodPost, path: "/api/v1/auth/forgot-password", body: `{"email":"legacy@example.com"}`},
		{method: http.MethodPost, path: "/api/v1/auth/onboarding", body: `{"name":"Legacy"}`, cookie: cookie},
		{method: http.MethodPatch, path: "/api/v1/account/email", body: `{"email":"new@example.com"}`, cookie: cookie},
		{method: http.MethodPost, path: "/api/v1/account/password/set", body: `{"password":"a replacement passphrase"}`, cookie: cookie},
		{method: http.MethodDelete, path: "/api/v1/account/password", cookie: cookie},
		{method: http.MethodDelete, path: "/api/v1/account", body: `{"confirm_email":"legacy@example.com"}`, cookie: cookie},
	} {
		expectError(t, environment.send(t, request), http.StatusNotFound, "not_found")
	}

	stillThere, err := environment.users.ByID(agent.ID)
	if err != nil || stillThere.Email != "legacy@example.com" || !stillThere.HasPassword() {
		t.Fatalf("staff account after retired routes = %#v, %v", stillThere, err)
	}
}
