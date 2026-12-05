package middleware

import (
	"net/http"
	"strings"

	"github.com/yash91989201/corbett-booking-be/internal/api"
	"github.com/yash91989201/corbett-booking-be/internal/ctxkeys"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/service"
)

// AuthMiddleware reads the session cookie and adds the session and user to
// the context. Requests without a valid cookie continue unauthenticated.
func AuthMiddleware(authService *service.AuthService, userService *service.UserService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("session_token")
			if err != nil || cookie.Value == "" {
				next.ServeHTTP(w, r)
				return
			}

			session, err := authService.AuthenticateSession(cookie.Value)
			if err != nil {
				authService.ClearSessionCookie(w)
				next.ServeHTTP(w, r)
				return
			}
			if restrictedBlocked(r, session) {
				api.Error(w, http.StatusForbidden, "password_change_required", "Change the temporary password before continuing.")
				return
			}
			user, err := userService.ByID(session.UserID)
			if err != nil {
				authService.ClearSessionCookie(w)
				next.ServeHTTP(w, r)
				return
			}
			user.PasswordSet = user.HasPassword()
			user.PasswordHash = nil
			ctx := ctxkeys.WithUser(r.Context(), user)
			ctx = ctxkeys.WithSession(ctx, session)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// restrictedBlocked denies every protected API operation to a restricted
// session except reading its own account, changing the password and signing
// out. SPA files still load, and the app redirects to the password change.
func restrictedBlocked(r *http.Request, session *model.Session) bool {
	if session == nil || !session.IsRestricted() || !strings.HasPrefix(r.URL.Path, "/api/") {
		return false
	}
	switch r.Method + " " + r.URL.Path {
	case "GET /api/v1/account", "POST /api/v1/account/password", "POST /api/v1/auth/logout",
		"GET /api/v1/csrf", "GET /api/v1/meta", "GET /api/v1/openapi.yaml":
		return false
	}
	return true
}
