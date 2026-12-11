package api

import (
	"net/http"

	"github.com/yash91989201/corbett-booking-be/internal/model"
)

// Route is one endpoint of the JSON API: a ServeMux pattern and its handler
// with every middleware applied.
type Route struct {
	Pattern string
	Handler http.HandlerFunc
}

// Wrap adds one middleware to a route handler.
type Wrap func(http.HandlerFunc) http.HandlerFunc

// Handlers are the API handlers the routes call.
type Handlers struct {
	Meta    *MetaHandler
	Auth    *AuthHandler
	Account *AccountHandler
	Staff   *StaffHandler
	Booking *BookingHandler
	Catalog *CatalogHandler
}

// Middleware are the route middleware from internal/middleware. They are
// passed in because internal/middleware imports this package.
type Middleware struct {
	// RequireAuth answers 401 without a session.
	RequireAuth Wrap
	// RateLimitAuth limits sign-in attempts per client IP.
	RateLimitAuth Wrap
}

// Routes lists every endpoint under /api/v1.
func Routes(h Handlers, m Middleware) []Route {
	return []Route{
		{"GET /api/v1/openapi.yaml", OpenAPI},
		{"GET /api/v1/csrf", CSRFToken},
		{"GET /api/v1/meta", h.Meta.Meta},
		{"POST /api/v1/auth/password", m.RateLimitAuth(h.Auth.PasswordAuth)},
		{"POST /api/v1/auth/logout", m.RequireAuth(h.Auth.Logout)},
		{"GET /api/v1/account", m.RequireAuth(h.Auth.Account)},
		{"POST /api/v1/account/password", m.RequireAuth(h.Account.ChangePassword)},
		{"GET /api/v1/admins", m.RequireAuth(h.Staff.List(model.RoleAdmin))},
		{"POST /api/v1/admins", m.RequireAuth(h.Staff.Create(model.RoleAdmin))},
		{"GET /api/v1/admins/{id}", m.RequireAuth(h.Staff.Get(model.RoleAdmin))},
		{"PATCH /api/v1/admins/{id}", m.RequireAuth(h.Staff.Update(model.RoleAdmin))},
		{"DELETE /api/v1/admins/{id}", m.RequireAuth(h.Staff.Delete(model.RoleAdmin))},
		{"POST /api/v1/admins/{id}/temporary-password", m.RequireAuth(h.Staff.IssueTemporaryPassword(model.RoleAdmin))},
		{"GET /api/v1/agents", m.RequireAuth(h.Staff.List(model.RoleAgent))},
		{"POST /api/v1/agents", m.RequireAuth(h.Staff.Create(model.RoleAgent))},
		{"GET /api/v1/agents/{id}", m.RequireAuth(h.Staff.Get(model.RoleAgent))},
		{"PATCH /api/v1/agents/{id}", m.RequireAuth(h.Staff.Update(model.RoleAgent))},
		{"DELETE /api/v1/agents/{id}", m.RequireAuth(h.Staff.Delete(model.RoleAgent))},
		{"POST /api/v1/agents/{id}/temporary-password", m.RequireAuth(h.Staff.IssueTemporaryPassword(model.RoleAgent))},
		{"GET /api/v1/stays", m.RequireAuth(h.Catalog.List)},
		{"POST /api/v1/stays", m.RequireAuth(h.Catalog.CreateStay)},
		{"PATCH /api/v1/stays/{id}", m.RequireAuth(h.Catalog.RenameStay)},
		{"POST /api/v1/stays/{id}/archive", m.RequireAuth(h.Catalog.ArchiveStay)},
		{"POST /api/v1/stays/{id}/rooms", m.RequireAuth(h.Catalog.CreateRoom)},
		{"PATCH /api/v1/stays/{id}/rooms/{roomId}", m.RequireAuth(h.Catalog.RenameRoom)},
		{"POST /api/v1/stays/{id}/rooms/{roomId}/archive", m.RequireAuth(h.Catalog.ArchiveRoom)},
		{"GET /api/v1/bookings", m.RequireAuth(h.Booking.List)},
		{"POST /api/v1/bookings", m.RequireAuth(h.Booking.Create)},
		{"GET /api/v1/bookings/options", m.RequireAuth(h.Booking.Options)},
		{"GET /api/v1/bookings/{id}", m.RequireAuth(h.Booking.Detail)},
		{"POST /api/v1/bookings/{id}/test", m.RequireAuth(h.Booking.CreateTest)},
		{"PATCH /api/v1/bookings/{id}", m.RequireAuth(h.Booking.Update)},
		{"DELETE /api/v1/bookings/{id}", m.RequireAuth(h.Booking.Delete)},
		{"GET /api/v1/bookings/{id}/changes", m.RequireAuth(h.Booking.Changes)},
		{"GET /api/v1/bookings/{id}/logs", m.RequireAuth(h.Booking.Logs)},
		{"POST /api/v1/bookings/{id}/readiness", m.RequireAuth(h.Booking.Readiness)},
		{"DELETE /api/v1/bookings/{id}/readiness", m.RequireAuth(h.Booking.ReleaseReadiness)},
		{"POST /api/v1/bookings/{id}/start", m.RequireAuth(h.Booking.StartRun)},
		{"POST /api/v1/bookings/{id}/progress", m.RequireAuth(h.Booking.ProgressRun)},
		{"POST /api/v1/bookings/{id}/report", m.RequireAuth(h.Booking.ReportRun)},
		{"PUT /api/v1/bookings/{id}/feedback", m.RequireAuth(h.Booking.Feedback)},
		{"GET /api/v1/bookings/{id}/passengers/{passengerId}/identity", m.RequireAuth(h.Booking.Identity)},
		{"PUT /api/v1/bookings/{id}/passengers/{passengerId}/documents/{side}", m.RequireAuth(h.Booking.PutDocument)},
		{"GET /api/v1/bookings/{id}/passengers/{passengerId}/documents/{side}", m.RequireAuth(h.Booking.GetDocument)},
		{"DELETE /api/v1/bookings/{id}/passengers/{passengerId}/documents/{side}", m.RequireAuth(h.Booking.DeleteDocument)},
	}
}
