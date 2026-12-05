package api

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/yash91989201/corbett-booking-be/internal/validation"
)

type passwordLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Logout revokes the cookie session and clears its cookie.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.authService.EndSession(r); err != nil {
		slog.Error("failed to revoke session during logout", "error", err)
		ServiceError(w, err)
		return
	}
	h.authService.ClearSessionCookie(w)
	NoContent(w)
}

// PasswordAuth signs staff in with email and password and sets the HTTP-only
// session cookie. Every failed attempt answers the same 401.
func (h *AuthHandler) PasswordAuth(w http.ResponseWriter, r *http.Request) {
	var request passwordLoginRequest
	if !Decode(w, r, &request) {
		return
	}
	email := strings.TrimSpace(request.Email)
	fields := map[string]string{}
	if err := validation.ValidateEmail(email); err != nil {
		fields["email"] = FieldMessage(err)
	}
	if request.Password == "" {
		fields["password"] = "Password is required."
	}
	if len(fields) > 0 {
		ValidationError(w, fields)
		return
	}

	user, err := h.authService.Login(email, request.Password)
	if err != nil {
		slog.Warn("password login failed", "error", err)
		ServiceError(w, err)
		return
	}

	session, _, err := h.authService.StartSignInSession(w, r, user)
	if err != nil {
		slog.Error("failed to create session", "error", err, "user_id", user.ID)
		ServiceError(w, err)
		return
	}

	fresh, err := h.userService.ByID(user.ID)
	if err != nil {
		ServiceError(w, err)
		return
	}
	slog.Info("staff signed in with password", "user_id", user.ID)
	JSON(w, http.StatusOK, CookieSession{ExpiresAt: session.ExpiresAt.UTC(), User: NewUser(fresh)})
}
