package middleware

import (
	"net/http"

	"github.com/yash91989201/corbett-booking-be/internal/api"
	"github.com/yash91989201/corbett-booking-be/internal/ctxkeys"
)

// RequireAuthAPI answers 401 unauthenticated when the request has no session.
func RequireAuthAPI(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ctxkeys.User(r.Context()) == nil {
			api.Error(w, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
			return
		}
		next.ServeHTTP(w, r)
	}
}

// APINotFound answers every unknown path under /api/ so it never reaches the
// HTML not found page.
func APINotFound(w http.ResponseWriter, _ *http.Request) {
	api.Error(w, http.StatusNotFound, "not_found", "The requested API endpoint does not exist.")
}
