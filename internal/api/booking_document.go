package api

import (
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"

	"github.com/yash91989201/corbett-booking-be/internal/ctxkeys"
	"github.com/yash91989201/corbett-booking-be/internal/service"
)

// PutDocument accepts one raw JPEG or PNG body and attaches it to a passenger
// side inside the booking write boundary.
func (h *BookingHandler) PutDocument(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || (mediaType != "image/jpeg" && mediaType != "image/png") {
		Error(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Send the image as image/jpeg or image/png.")
		return
	}
	body := http.MaxBytesReader(w, r.Body, service.MaxDocumentBytes)
	data, err := io.ReadAll(body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			Error(w, http.StatusRequestEntityTooLarge, "body_too_large", "The image is too large. Maximum size is 8 MiB.")
			return
		}
		Error(w, http.StatusBadRequest, "invalid_body", "The image body could not be read.")
		return
	}
	if err := h.bookings.PutDocument(ctxkeys.User(r.Context()), r.PathValue("id"),
		r.PathValue("passengerId"), r.PathValue("side"), mediaType, data); err != nil {
		ServiceError(w, err)
		return
	}
	NoContent(w)
}

// GetDocument streams one authorized private image; no storage URL is exposed.
func (h *BookingHandler) GetDocument(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	content, err := h.bookings.GetDocument(ctxkeys.User(r.Context()), r.PathValue("id"),
		r.PathValue("passengerId"), r.PathValue("side"))
	if err != nil {
		ServiceError(w, err)
		return
	}
	defer content.Body.Close()
	w.Header().Set("Content-Type", content.MediaType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Length", strconv.FormatInt(content.Size, 10))
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, content.Body); err != nil {
		slog.Debug("write booking document failed", "error", err)
	}
}

// DeleteDocument detaches one side and queues its object for cleanup.
func (h *BookingHandler) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	if err := h.bookings.DeleteDocument(ctxkeys.User(r.Context()), r.PathValue("id"),
		r.PathValue("passengerId"), r.PathValue("side")); err != nil {
		ServiceError(w, err)
		return
	}
	NoContent(w)
}
