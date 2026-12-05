package middleware

import (
	"net/http"

	"github.com/yash91989201/corbett-booking-be/internal/api"
)

// renderMiddlewareError answers every middleware error with the JSON error
// envelope. A headless project has no pages.
func renderMiddlewareError(w http.ResponseWriter, _ *http.Request, status int, _, description string) {
	api.Error(w, status, api.CodeForStatus(status), description)
}
