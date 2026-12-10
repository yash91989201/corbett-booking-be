package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/yash91989201/corbett-booking-be/internal/api"
	"github.com/yash91989201/corbett-booking-be/internal/identitycrypto"
	"github.com/yash91989201/corbett-booking-be/internal/middleware"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/service"
	"github.com/yash91989201/corbett-booking-be/internal/testutil"
)

const testPassword = "correct horse battery staple"

// testSupportEmail is the support address GET /api/v1/meta answers.
const testSupportEmail = "support@example.com"

// testCSRFToken has the length of a real CSRF token, so cookie requests can
// send it as cookie and header.
var testCSRFToken = strings.Repeat("c", 43)

// apiEnvironment runs API requests through the same middleware the router
// uses, against a fresh database.
type apiEnvironment struct {
	database  *sqlx.DB
	auth      *service.AuthService
	users     *service.UserService
	accounts  *service.AccountService
	bookings  *service.BookingService
	routes    []api.Route
	handler   http.Handler
	documents *testutil.MemoryStorage
}

func newAPIEnvironment(t *testing.T) *apiEnvironment {
	t.Helper()
	database := testutil.NewDatabase(t)
	userRepository := repository.NewUserRepository(database)
	accounts := repository.NewAccountRepository(database)
	sessions := repository.NewSessionRepository(database)
	auth := service.NewAuthService(userRepository, sessions, false, 7*24*time.Hour)
	auth.UseAccounts(accounts)
	users := service.NewUserService(userRepository)
	accountService := service.NewAccountService(accounts, userRepository, repository.NewAdminRepository(database), auth)
	cipher, err := identitycrypto.New("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", "test")
	if err != nil {
		t.Fatal(err)
	}
	documents := testutil.NewMemoryStorage()
	bookings := service.NewBookingService(repository.NewBookingRepository(database), cipher)
	bookings.UseDocuments(repository.NewBookingDocumentRepository(database), documents)
	bookings.UseChangeHistory(repository.NewBookingChangeRepository(database))
	bookings.UseRunRecords(repository.NewBookingRunRepository(database))
	environment := &apiEnvironment{
		database:  database,
		auth:      auth,
		users:     users,
		accounts:  accountService,
		bookings:  bookings,
		documents: documents,
	}

	clientIPs := middleware.NewClientIPResolver(nil)
	handlers := api.Handlers{
		Meta:    api.NewMetaHandler(testSupportEmail),
		Auth:    api.NewAuthHandler(auth, users),
		Account: api.NewAccountHandler(auth, users, accountService),
		Staff:   api.NewStaffHandler(accountService),
		Booking: api.NewBookingHandler(bookings),
		Catalog: api.NewCatalogHandler(service.NewCatalogService(repository.NewCatalogRepository(database))),
	}
	routeMiddleware := api.Middleware{
		RequireAuth:   middleware.RequireAuthAPI,
		RateLimitAuth: middleware.RateLimitAuth(clientIPs),
	}
	environment.routes = api.Routes(handlers, routeMiddleware)
	mux := http.NewServeMux()
	for _, route := range environment.routes {
		mux.HandleFunc(route.Pattern, route.Handler)
	}
	mux.HandleFunc("/api/", middleware.APINotFound)
	environment.handler = middleware.Chain(
		mux,
		middleware.CSRFProtection(false, clientIPs),
		middleware.AuthMiddleware(auth, users),
	)
	return environment
}

// apiRequest describes one call. Cookie sends a session cookie together with
// a valid CSRF token.
type apiRequest struct {
	method  string
	path    string
	body    string
	bearer  string
	cookie  string
	cookies []*http.Cookie
}

func (e *apiEnvironment) send(t *testing.T, request apiRequest) *httptest.ResponseRecorder {
	t.Helper()
	var httpRequest *http.Request
	if request.body == "" {
		httpRequest = httptest.NewRequest(request.method, request.path, nil)
	} else {
		httpRequest = httptest.NewRequest(request.method, request.path, strings.NewReader(request.body))
		httpRequest.Header.Set("Content-Type", "application/json")
	}
	httpRequest.Header.Set("User-Agent", "goilerplate-test/1.0")
	if request.bearer != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+request.bearer)
	}
	if request.cookie != "" {
		httpRequest.AddCookie(&http.Cookie{Name: "session_token", Value: request.cookie})
	}
	if strings.HasPrefix(request.path, "/api/") && request.method != http.MethodGet {
		httpRequest.AddCookie(&http.Cookie{Name: "csrf_token", Value: testCSRFToken})
		httpRequest.Header.Set("X-CSRF-Token", testCSRFToken)
	}
	for _, cookie := range request.cookies {
		httpRequest.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	e.handler.ServeHTTP(recorder, httpRequest)
	return recorder
}

// signIn creates the session the sign-in would create for userID and returns
// its raw token.
func (e *apiEnvironment) signIn(t *testing.T, userID string) string {
	t.Helper()
	user, err := e.users.ByID(userID)
	if err != nil {
		t.Fatalf("load user: %v", err)
	}
	recorder := httptest.NewRecorder()
	_, token, err := e.auth.StartSignInSession(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/auth/password", nil), user)
	if err != nil {
		t.Fatalf("StartSignInSession() error = %v", err)
	}
	return token
}

func seedVerifiedUser(t *testing.T, environment *apiEnvironment, id, name string) *model.User {
	t.Helper()
	return testutil.SeedUser(t, environment.database, testutil.UserOptions{
		ID: id, Email: id + "@example.com", Name: name,
		Password: testPassword, Verified: true,
	}).User
}

func expectStatus(t *testing.T, recorder *httptest.ResponseRecorder, status int) {
	t.Helper()
	if recorder.Code != status {
		t.Fatalf("status = %d, want %d, body %s", recorder.Code, status, recorder.Body.String())
	}
}

func decodeBody[T any](t *testing.T, recorder *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	err := json.Unmarshal(recorder.Body.Bytes(), &value)
	if err != nil {
		t.Fatalf("decode %q: %v", recorder.Body.String(), err)
	}
	return value
}

// expectError checks status and code of an error envelope and returns it.
func expectError(t *testing.T, recorder *httptest.ResponseRecorder, status int, code string) api.ErrorDetail {
	t.Helper()
	expectStatus(t, recorder, status)
	detail := decodeBody[api.ErrorBody](t, recorder).Error
	if detail.Code != code {
		t.Fatalf("code = %q, want %q, body %s", detail.Code, code, recorder.Body.String())
	}
	return detail
}
