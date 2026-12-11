package api

import (
	"net/http"

	"github.com/yash91989201/corbett-booking-be/internal/ctxkeys"
	"github.com/yash91989201/corbett-booking-be/internal/service"
)

// Readiness records that the assigned agent loaded the booking site for one
// attempt.
func (h *BookingHandler) Readiness(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var in service.RunAttemptInput
	if !Decode(w, r, &in) {
		return
	}
	state, err := h.bookings.Readiness(ctxkeys.User(r.Context()), r.PathValue("id"), in)
	if err != nil {
		ServiceError(w, err)
		return
	}
	JSON(w, http.StatusOK, state)
}

// ReleaseReadiness withdraws an unstarted attempt.
func (h *BookingHandler) ReleaseReadiness(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var in service.RunAttemptInput
	if !Decode(w, r, &in) {
		return
	}
	if err := h.bookings.ReleaseReadiness(ctxkeys.User(r.Context()), r.PathValue("id"), in); err != nil {
		ServiceError(w, err)
		return
	}
	NoContent(w)
}

// StartRun claims the scheduled start for the live ready attempt.
func (h *BookingHandler) StartRun(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var in service.RunAttemptInput
	if !Decode(w, r, &in) {
		return
	}
	state, err := h.bookings.StartRun(ctxkeys.User(r.Context()), r.PathValue("id"), in)
	if err != nil {
		ServiceError(w, err)
		return
	}
	JSON(w, http.StatusOK, state)
}

// ProgressRun moves a claimed attempt to BOOKING.
func (h *BookingHandler) ProgressRun(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var in service.RunAttemptInput
	if !Decode(w, r, &in) {
		return
	}
	state, err := h.bookings.ProgressRun(ctxkeys.User(r.Context()), r.PathValue("id"), in)
	if err != nil {
		ServiceError(w, err)
		return
	}
	JSON(w, http.StatusOK, state)
}

// ReportRun accepts the outcome and buffered logs for the claimed attempt.
func (h *BookingHandler) ReportRun(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var in service.AgentRunReportInput
	if !Decode(w, r, &in) {
		return
	}
	report, err := h.bookings.ReportRun(ctxkeys.User(r.Context()), r.PathValue("id"), in)
	if err != nil {
		ServiceError(w, err)
		return
	}
	JSON(w, http.StatusOK, report)
}
