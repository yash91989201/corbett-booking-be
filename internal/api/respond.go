// Package api serves the JSON API under /api/v1. Handlers call the same
// services as the HTML handlers and only translate between JSON and models.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/service"
)

// ErrorBody is the envelope of every non-2xx JSON response.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail carries a stable lowercase snake case code, a message for
// humans, and per-field messages for validation errors.
type ErrorDetail struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// JSON writes value as a JSON response with the given status.
func JSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		slog.Error("encode json response failed", "error", err)
		writeBody(w, http.StatusInternalServerError, []byte(`{"error":{"code":"internal","message":"Something went wrong. Please try again."}}`))
		return
	}
	writeBody(w, status, body)
}

// NoContent writes an empty 204 response.
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// Error writes the error envelope with a code and a message.
func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, ErrorBody{Error: ErrorDetail{Code: code, Message: message}})
}

// ValidationMessage is the message of every validation_failed error.
const ValidationMessage = "Check the highlighted fields and try again."

// ValidationError writes a 422 validation_failed envelope with one message
// per invalid field.
func ValidationError(w http.ResponseWriter, fields map[string]string) {
	JSON(w, http.StatusUnprocessableEntity, ErrorBody{Error: ErrorDetail{
		Code:    "validation_failed",
		Message: ValidationMessage,
		Fields:  fields,
	}})
}

// ServiceError maps a service or repository error to its status and code.
// Unknown errors are logged and answered with 500 internal.
func ServiceError(w http.ResponseWriter, err error) {
	status, detail, known := ErrorFor(err)
	if !known {
		slog.Error("api request failed", "error", err)
	}
	JSON(w, status, ErrorBody{Error: detail})
}

// ErrorFor returns the status and error detail the API answers for a service
// or repository error. Other transports, like the MCP server, use it to report
// the same codes. known is false for errors without a mapping; they get 500
// internal and the caller should log them.
func ErrorFor(err error) (int, ErrorDetail, bool) {
	var fields service.BookingFieldErrors
	if errors.As(err, &fields) {
		return http.StatusUnprocessableEntity, ErrorDetail{Code: "validation_failed", Message: ValidationMessage, Fields: fields}, true
	}
	for _, known := range serviceErrors {
		if !errors.Is(err, known.err) {
			continue
		}
		if known.field != "" {
			return http.StatusUnprocessableEntity, ErrorDetail{
				Code:    "validation_failed",
				Message: ValidationMessage,
				Fields:  map[string]string{known.field: known.message},
			}, true
		}
		return known.status, ErrorDetail{Code: known.code, Message: known.message}, true
	}
	return http.StatusInternalServerError, ErrorDetail{Code: "internal", Message: "Something went wrong. Please try again."}, false
}

// CodeForStatus returns the default code for a status, used by middleware
// errors that have no more specific code.
func CodeForStatus(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "bad_request"
	case http.StatusUnauthorized:
		return "unauthenticated"
	case http.StatusForbidden:
		return "forbidden"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusMethodNotAllowed:
		return "method_not_allowed"
	case http.StatusConflict:
		return "conflict"
	case http.StatusRequestEntityTooLarge:
		return "body_too_large"
	case http.StatusUnsupportedMediaType:
		return "unsupported_media_type"
	case http.StatusUnprocessableEntity:
		return "validation_failed"
	case http.StatusTooManyRequests:
		return "rate_limited"
	}
	if status >= http.StatusInternalServerError {
		return "internal"
	}
	return "error"
}

func writeBody(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, err := w.Write(append(body, '\n'))
	if err != nil {
		slog.Debug("write json response failed", "error", err)
	}
}

// serviceError maps one sentinel error. A field turns the answer into a 422
// validation error for that field.
type serviceError struct {
	err     error
	status  int
	code    string
	message string
	field   string
}

var serviceErrors = []serviceError{
	{err: service.ErrInvalidCredentials, status: http.StatusUnauthorized, code: "invalid_credentials", message: "Invalid email or password."},
	{err: service.ErrTemporaryPassword, status: http.StatusUnauthorized, code: "temporary_password_expired", message: "This temporary password has expired. Ask your manager for a new one."},
	{err: service.ErrInvalidEmail, field: "email", message: "Enter a valid email address."},
	{err: service.ErrWeakPassword, field: "password", message: "Password must be at least 12 characters."},
	{err: service.ErrInvalidCurrentPassword, field: "current_password", message: "Current password is incorrect."},
	{err: service.ErrAccountPermission, status: http.StatusForbidden, code: "forbidden", message: "Your role cannot manage this account."},
	{err: service.ErrStaffSelfService, status: http.StatusForbidden, code: "forbidden", message: "Staff credentials are managed by an administrator."},
	{err: service.ErrPasswordRequiresEmail, field: "password", message: "Changing the login email requires a temporary password."},
	{err: service.ErrPasswordUnchanged, field: "new_password", message: "Choose a password that differs from the temporary password."},
	{err: service.ErrInvalidWhatsAppNumber, field: "whatsapp_number", message: "Enter a WhatsApp number with the country code."},
	{err: service.ErrBookingPermission, status: http.StatusForbidden, code: "forbidden", message: "Your role cannot access this booking."},
	{err: repository.ErrBookingNotFound, status: http.StatusNotFound, code: "not_found", message: "The booking was not found."},
	{err: repository.ErrDocumentNotFound, status: http.StatusNotFound, code: "not_found", message: "The document was not found."},
	{err: repository.ErrBookingNotEditable, status: http.StatusConflict, code: "booking_started", message: "The booking can no longer be changed."},
	{err: repository.ErrBookingRevisionStale, status: http.StatusConflict, code: "stale_revision", message: "The booking has changed. Reload it before saving."},
	{err: repository.ErrBookingRunAttempt, status: http.StatusConflict, code: "stale_attempt", message: "This run attempt is no longer current. Reload the booking."},
	{err: repository.ErrBookingRunNotReady, status: http.StatusConflict, code: "not_ready", message: "Report readiness before starting the booking."},
	{err: repository.ErrBookingStartEarly, status: http.StatusConflict, code: "start_too_early", message: "The booking cannot start before its scheduled time."},
	{err: repository.ErrBookingRunState, status: http.StatusConflict, code: "invalid_run_state", message: "The booking is not in a state that allows this run operation."},
	{err: repository.ErrBookingRunConflict, status: http.StatusConflict, code: "run_conflict", message: "The run report conflicts with an accepted value."},
	{err: repository.ErrBookingTestRun, status: http.StatusConflict, code: "test_booking", message: "This booking cannot use the agent run path."},
	{err: repository.ErrBookingTestLimit, status: http.StatusConflict, code: "test_limit_reached", message: "This booking already has three test runs."},
	{err: repository.ErrBookingInvalidTestSource, status: http.StatusConflict, code: "invalid_test_source", message: "Create a test from a real CREATED booking."},
	{err: repository.ErrBookingHasTests, status: http.StatusConflict, code: "booking_has_tests", message: "Delete the test bookings before deleting this booking."},
	{err: repository.ErrBookingAgentNotFound, field: "agent_id", message: "Choose an existing agent."},
	{err: repository.ErrCatalogNotFound, status: http.StatusNotFound, code: "not_found", message: "The catalog entry was not found."},
	{err: repository.ErrDuplicateStayName, status: http.StatusConflict, code: "duplicate_stay_name", message: "A stay with this name already exists."},
	{err: repository.ErrDuplicateRoomName, status: http.StatusConflict, code: "duplicate_room_name", message: "A room with this name already exists in this stay."},
	{err: repository.ErrStayNotFound, field: "stay_id", message: "Choose an existing stay."},
	{err: repository.ErrRoomNotFound, field: "room_id", message: "Choose an existing room."},
	{err: repository.ErrRoomStayMismatch, field: "room_id", message: "Choose a room of the selected stay."},
	{err: repository.ErrStayArchived, field: "stay_id", message: "Choose an active stay."},
	{err: repository.ErrRoomArchived, field: "room_id", message: "Choose an active room."},
	{err: repository.ErrDuplicateEmail, status: http.StatusConflict, code: "email_taken", message: "An account with this email address already exists."},
	{err: repository.ErrUserNotFound, status: http.StatusNotFound, code: "not_found", message: "The user was not found."},
	{err: repository.ErrSessionNotFound, status: http.StatusNotFound, code: "not_found", message: "The session was not found."},
	{err: repository.ErrCredentialChanged, status: http.StatusUnauthorized, code: "invalid_credentials", message: "Invalid email or password."},
}
