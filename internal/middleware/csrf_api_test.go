package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCSRFProtectionRequiresTokenOnAPIWrites(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password", nil)
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: generateCSRFToken()})
	recorder := httptest.NewRecorder()

	CSRFProtection(false, NewClientIPResolver(nil))(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("handler was called without a CSRF token")
	})).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", recorder.Code)
	}
}

func TestCSRFProtectionAcceptsAPIToken(t *testing.T) {
	token := generateCSRFToken()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password", nil)
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: token})
	request.Header.Set(csrfHeader, token)
	recorder := httptest.NewRecorder()

	CSRFProtection(false, NewClientIPResolver(nil))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", recorder.Code)
	}
}

func TestCSRFProtectionSkipsPageRequestsWithoutSession(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/login", nil)
	recorder := httptest.NewRecorder()

	CSRFProtection(false, NewClientIPResolver(nil))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", recorder.Code)
	}
}
