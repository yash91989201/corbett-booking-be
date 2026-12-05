package api

import (
	"log/slog"
	"net/http"

	"github.com/yash91989201/corbett-booking-be/internal/ctxkeys"
	"github.com/yash91989201/corbett-booking-be/internal/service"
	"github.com/yash91989201/corbett-booking-be/internal/validation"
)

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// AccountHandler serves the caller's own password change.
type AccountHandler struct {
	authService *service.AuthService
	userService *service.UserService
	accounts    *service.AccountService
}

func NewAccountHandler(authService *service.AuthService, userService *service.UserService, accounts *service.AccountService) *AccountHandler {
	return &AccountHandler{authService: authService, userService: userService, accounts: accounts}
}

// ChangePassword replaces the password. A temporary password yields a fresh
// normal session; a permanent password keeps the current session.
func (h *AccountHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user := ctxkeys.User(r.Context())
	var request changePasswordRequest
	if !Decode(w, r, &request) {
		return
	}
	fields := map[string]string{}
	if request.CurrentPassword == "" {
		fields["current_password"] = "Current password is required."
	}
	if err := validation.ValidatePassword(request.NewPassword); err != nil {
		fields["new_password"] = FieldMessage(err)
	}
	if len(fields) > 0 {
		ValidationError(w, fields)
		return
	}

	if user.MustChangePassword() {
		session, token, err := h.accounts.CompleteRequiredPasswordChange(r, user.ID, request.CurrentPassword, request.NewPassword)
		if err != nil {
			slog.Warn("required password change failed", "error", err, "user_id", user.ID)
			ServiceError(w, err)
			return
		}
		h.authService.SetSessionCookie(w, token, session.ExpiresAt)
		fresh, err := h.userService.ByID(user.ID)
		if err != nil {
			ServiceError(w, err)
			return
		}
		JSON(w, http.StatusOK, CookieSession{ExpiresAt: session.ExpiresAt.UTC(), User: NewUser(fresh)})
		return
	}

	if err := h.authService.UpdatePassword(user.ID, request.CurrentPassword, request.NewPassword); err != nil {
		slog.Warn("password update failed", "error", err, "user_id", user.ID)
		ServiceError(w, err)
		return
	}
	slog.Info("password updated", "user_id", user.ID)
	NoContent(w)
}
