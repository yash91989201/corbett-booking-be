package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/ctxkeys"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/service"
)

type BookingHandler struct{ bookings *service.BookingService }

func NewBookingHandler(bookings *service.BookingService) *BookingHandler {
	return &BookingHandler{bookings}
}

type passengerInput struct {
	ID          string  `json:"id"`
	Position    *int    `json:"position"`
	Name        string  `json:"name"`
	Gender      string  `json:"gender"`
	Age         *int    `json:"age"`
	PaxCategory string  `json:"pax_category"`
	TouristType string  `json:"tourist_type"`
	Nationality string  `json:"nationality"`
	IDType      string  `json:"id_type"`
	IDValue     *string `json:"id_value"`
}
type bookingWrite struct {
	ExpectedRevision json.RawMessage         `json:"expected_revision"`
	Name             *string                 `json:"name"`
	AgentID          *string                 `json:"agent_id"`
	ScheduledAt      *string                 `json:"scheduled_at"`
	Settings         *service.SettingsInput  `json:"settings"`
	Details          *service.StayInput      `json:"details"`
	Passengers       *[]passengerInput       `json:"passengers"`
	PaxCount         *service.PaxCountsInput `json:"pax_count"`
	BookingType      json.RawMessage         `json:"booking_type"`
}

func (v bookingWrite) roster() ([]service.PassengerInput, service.BookingFieldErrors) {
	if v.Passengers == nil {
		return nil, nil
	}
	p := make([]service.PassengerInput, len(*v.Passengers))
	errs := service.BookingFieldErrors{}
	for i, x := range *v.Passengers {
		if x.Position == nil || *x.Position != i+1 {
			errs["passengers"] = "passenger positions must match roster order starting at 1"
		}
		if x.Age == nil {
			errs["passengers"] = "passenger age is required"
		}
		age := 0
		if x.Age != nil {
			age = *x.Age
		}
		id := ""
		if x.IDValue != nil {
			id = *x.IDValue
		}
		p[i] = service.PassengerInput{ID: x.ID, Name: x.Name, Gender: x.Gender, Age: age, PaxCategory: x.PaxCategory, TouristType: x.TouristType, Nationality: x.Nationality, IDType: x.IDType, IDValue: id}
	}
	return p, errs
}

func (v bookingWrite) bookingType() (string, bool) {
	if v.BookingType == nil {
		return "", false
	}
	var value string
	if err := json.Unmarshal(v.BookingType, &value); err != nil {
		return "", true
	}
	return value, true
}

type bookingDetails struct {
	CheckIn      string `json:"check_in"`
	CheckOut     string `json:"check_out"`
	RoomCount    int    `json:"room_count"`
	RoomID       string `json:"room_id"`
	StayID       string `json:"stay_id"`
	StayName     string `json:"stay_name"`
	RoomName     string `json:"room_name"`
	StayArchived bool   `json:"stay_archived"`
	RoomArchived bool   `json:"room_archived"`
}
type bookingView struct {
	*model.Booking
	Details    bookingDetails           `json:"details"`
	PaxCount   model.PaxCounts          `json:"pax_count"`
	Passengers []model.BookingPassenger `json:"passengers"`
}

func view(d *service.BookingDetail) any {
	return struct {
		Booking bookingView `json:"booking"`
	}{bookingView{d.Booking, bookingDetails{
		d.Details.CheckIn.Format(time.DateOnly), d.Details.CheckOut.Format(time.DateOnly), d.Details.RoomCount,
		d.Details.RoomID, d.Details.StayID, d.Details.StayName, d.Details.RoomName,
		d.Details.StayArchived, d.Details.RoomArchived,
	}, d.PaxCount, d.Passengers}}
}
func noStore(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }
func (h *BookingHandler) Options(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	v, e := h.bookings.Options(ctxkeys.User(r.Context()))
	if e != nil {
		ServiceError(w, e)
		return
	}
	JSON(w, 200, v)
}
func (h *BookingHandler) List(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	limit := 0
	if s := r.URL.Query().Get("limit"); s != "" {
		n, e := strconv.Atoi(s)
		if e != nil || n == 0 {
			ValidationError(w, map[string]string{"limit": "limit must be between 1 and 100"})
			return
		}
		limit = n
	}
	v, e := h.bookings.List(ctxkeys.User(r.Context()), r.URL.Query().Get("cursor"), limit)
	if e != nil {
		ServiceError(w, e)
		return
	}
	var cursor *string
	if v.NextCursor != "" {
		cursor = &v.NextCursor
	}
	JSON(w, 200, struct {
		Items      []service.BookingSummary `json:"items"`
		NextCursor *string                  `json:"next_cursor"`
	}{v.Bookings, cursor})
}
func (h *BookingHandler) Detail(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	v, e := h.bookings.Detail(ctxkeys.User(r.Context()), r.PathValue("id"))
	if e != nil {
		ServiceError(w, e)
		return
	}
	JSON(w, 200, view(v))
}
func (h *BookingHandler) Identity(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	v, err := h.bookings.Identity(ctxkeys.User(r.Context()), r.PathValue("id"), r.PathValue("passengerId"))
	if err != nil {
		ServiceError(w, err)
		return
	}
	JSON(w, 200, v)
}

// maxCreateDocuments is the six-passenger, two-side image maximum.
const maxCreateDocuments = 6 * 2

// maxCreateMultipartBytes bounds one multipart create: every image, the JSON
// configuration part, and MIME framing.
const maxCreateMultipartBytes = int64(maxCreateDocuments*service.MaxDocumentBytes) + MaxBodyBytes + (1 << 20)

var createDocumentPart = regexp.MustCompile(`^passengers\[([1-6])\]\.documents\.(front|back)$`)

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		Error(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Send the request body as application/json or multipart/form-data.")
		return
	}
	switch mediaType {
	case "application/json":
		var v bookingWrite
		if !Decode(w, r, &v) {
			return
		}
		h.create(w, r, v, nil)
	case "multipart/form-data":
		h.createMultipart(w, r)
	default:
		Error(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Send the request body as application/json or multipart/form-data.")
	}
}

// createMultipart reads one JSON configuration part and spools at most
// twelve bounded image parts before validating the configuration.
func (h *BookingHandler) createMultipart(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCreateMultipartBytes)
	reader, err := r.MultipartReader()
	if err != nil {
		Error(w, http.StatusBadRequest, "invalid_body", "The multipart body could not be read.")
		return
	}
	var config []byte
	var uploads []service.DocumentUpload
	var tempFiles []string
	defer func() {
		for _, path := range tempFiles {
			_ = os.Remove(path)
		}
	}()
	seen := make(map[string]bool, maxCreateDocuments)
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			if multipartTooLarge(err) {
				Error(w, http.StatusRequestEntityTooLarge, "body_too_large", "The request body is too large.")
				return
			}
			Error(w, http.StatusBadRequest, "invalid_body", "The multipart body could not be read.")
			return
		}
		name := part.FormName()
		if name == "booking" {
			if config != nil {
				Error(w, http.StatusBadRequest, "invalid_body", "Send one booking configuration part.")
				return
			}
			config, err = io.ReadAll(io.LimitReader(part, MaxBodyBytes+1))
			if err != nil {
				Error(w, http.StatusBadRequest, "invalid_body", "The multipart body could not be read.")
				return
			}
			if len(config) > MaxBodyBytes {
				Error(w, http.StatusRequestEntityTooLarge, "body_too_large", "The request body is too large.")
				return
			}
			continue
		}
		match := createDocumentPart.FindStringSubmatch(name)
		if match == nil {
			Error(w, http.StatusBadRequest, "invalid_body", "The multipart body contains an unknown part.")
			return
		}
		position, _ := strconv.Atoi(match[1])
		side := model.DocumentSideFront
		if match[2] == "back" {
			side = model.DocumentSideBack
		}
		if seen[name] {
			ValidationError(w, map[string]string{documentField(position, side): "each document side may be uploaded once"})
			return
		}
		seen[name] = true
		mediaType, _, err := mime.ParseMediaType(part.Header.Get("Content-Type"))
		if err != nil || (mediaType != "image/jpeg" && mediaType != "image/png") {
			ValidationError(w, map[string]string{documentField(position, side): "Choose a JPEG or PNG image."})
			return
		}
		file, err := os.CreateTemp("", "booking-document-*")
		if err != nil {
			ServiceError(w, err)
			return
		}
		tempFiles = append(tempFiles, file.Name())
		written, copyErr := io.Copy(file, io.LimitReader(part, service.MaxDocumentBytes+1))
		closeErr := file.Close()
		if copyErr != nil || closeErr != nil {
			if multipartTooLarge(copyErr) {
				Error(w, http.StatusRequestEntityTooLarge, "body_too_large", "The request body is too large.")
				return
			}
			Error(w, http.StatusBadRequest, "invalid_body", "The multipart body could not be read.")
			return
		}
		if written > service.MaxDocumentBytes {
			Error(w, http.StatusRequestEntityTooLarge, "body_too_large", "Each image must be between 30 KB and 2 MB.")
			return
		}
		path := file.Name()
		uploads = append(uploads, service.DocumentUpload{
			Position: position, Side: side, MediaType: mediaType,
			Open: func() (io.ReadCloser, error) { return os.Open(path) },
		})
	}
	if config == nil {
		Error(w, http.StatusBadRequest, "invalid_body", "Send one booking configuration part.")
		return
	}
	var v bookingWrite
	decoder := json.NewDecoder(bytes.NewReader(config))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&v); err != nil {
		Error(w, http.StatusBadRequest, "invalid_body", decodeMessage(err))
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		Error(w, http.StatusBadRequest, "invalid_body", "The request body must contain a single JSON object.")
		return
	}
	h.create(w, r, v, uploads)
}

func multipartTooLarge(err error) bool {
	var tooLarge *http.MaxBytesError
	return errors.As(err, &tooLarge)
}

// documentField maps a 1-based part position to the 0-based roster field key
// every other passenger validation error uses.
func documentField(position int, side model.DocumentSide) string {
	return fmt.Sprintf("passengers[%d].documents.%s", position-1, strings.ToLower(string(side)))
}

// create validates one booking write and commits it with its optional images.
func (h *BookingHandler) create(w http.ResponseWriter, r *http.Request, v bookingWrite, uploads []service.DocumentUpload) {
	if v.ExpectedRevision != nil {
		Error(w, 400, "invalid_body", "The request body is not valid JSON for this endpoint.")
		return
	}
	p, errs := v.roster()
	if v.Name == nil || v.AgentID == nil || v.ScheduledAt == nil || v.Settings == nil || v.Details == nil || v.PaxCount == nil || v.Passengers == nil {
		ValidationError(w, map[string]string{"booking": "all booking fields are required"})
		return
	}
	if len(errs) > 0 {
		ValidationError(w, errs)
		return
	}
	bookingType, _ := v.bookingType()
	d, e := h.bookings.CreateWithDocuments(ctxkeys.User(r.Context()), service.CreateBookingInput{Name: *v.Name, AgentID: *v.AgentID, BookingType: bookingType, ScheduledAt: *v.ScheduledAt, Settings: *v.Settings, Details: *v.Details, PaxCount: *v.PaxCount, Passengers: p}, uploads)
	if e != nil {
		ServiceError(w, e)
		return
	}
	w.Header().Set("Location", "/api/v1/bookings/"+d.Booking.ID)
	JSON(w, 201, view(d))
}

// bookingTestWrite is one dry-run schedule under a source booking.
type bookingTestWrite struct {
	ExpectedRevision *int64 `json:"expected_revision"`
	ScheduledAt      string `json:"scheduled_at"`
	CheckIn          string `json:"check_in"`
	CheckOut         string `json:"check_out"`
	AgentID          string `json:"agent_id"`
}

func (h *BookingHandler) CreateTest(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var v bookingTestWrite
	if !Decode(w, r, &v) {
		return
	}
	if v.ExpectedRevision == nil || *v.ExpectedRevision < 1 {
		ValidationError(w, map[string]string{"expected_revision": "expected_revision is required"})
		return
	}
	d, e := h.bookings.CreateTest(ctxkeys.User(r.Context()), r.PathValue("id"), service.CreateTestBookingInput{
		ExpectedRevision: *v.ExpectedRevision, ScheduledAt: v.ScheduledAt,
		CheckIn: v.CheckIn, CheckOut: v.CheckOut, AgentID: v.AgentID,
	})
	if e != nil {
		ServiceError(w, e)
		return
	}
	w.Header().Set("Location", "/api/v1/bookings/"+d.Booking.ID)
	JSON(w, 201, view(d))
}

func (h *BookingHandler) Update(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var v bookingWrite
	if !Decode(w, r, &v) {
		return
	}
	var revision int64
	if len(v.ExpectedRevision) == 0 || string(v.ExpectedRevision) == "null" || json.Unmarshal(v.ExpectedRevision, &revision) != nil || revision < 1 {
		ValidationError(w, map[string]string{"expected_revision": "expected_revision is required"})
		return
	}
	p, errs := v.roster()
	if len(errs) > 0 {
		ValidationError(w, errs)
		return
	}
	var pp *[]service.PassengerInput
	if v.Passengers != nil {
		pp = &p
	}
	var bookingType *string
	if value, present := v.bookingType(); present {
		bookingType = &value
	}
	d, e := h.bookings.Update(ctxkeys.User(r.Context()), r.PathValue("id"), service.UpdateBookingInput{ExpectedRevision: revision, Name: v.Name, AgentID: v.AgentID, BookingType: bookingType, ScheduledAt: v.ScheduledAt, Settings: v.Settings, Details: v.Details, Passengers: pp, PaxCount: v.PaxCount})
	if e != nil {
		ServiceError(w, e)
		return
	}
	JSON(w, 200, view(d))
}
func (h *BookingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	if e := h.bookings.Delete(ctxkeys.User(r.Context()), r.PathValue("id")); e != nil {
		ServiceError(w, e)
		return
	}
	NoContent(w)
}
func (h *BookingHandler) Changes(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	limit := 0
	if s := r.URL.Query().Get("limit"); s != "" {
		n, e := strconv.Atoi(s)
		if e != nil || n == 0 {
			ValidationError(w, map[string]string{"limit": "limit must be between 1 and 100"})
			return
		}
		limit = n
	}
	v, e := h.bookings.Changes(ctxkeys.User(r.Context()), r.PathValue("id"), r.URL.Query().Get("cursor"), limit)
	if e != nil {
		ServiceError(w, e)
		return
	}
	JSON(w, 200, v)
}
func (h *BookingHandler) Logs(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	limit := 0
	if s := r.URL.Query().Get("limit"); s != "" {
		n, e := strconv.Atoi(s)
		if e != nil || n == 0 {
			ValidationError(w, map[string]string{"limit": "limit must be between 1 and 100"})
			return
		}
		limit = n
	}
	v, e := h.bookings.Logs(ctxkeys.User(r.Context()), r.PathValue("id"), r.URL.Query().Get("cursor"), limit)
	if e != nil {
		ServiceError(w, e)
		return
	}
	JSON(w, 200, v)
}
func (h *BookingHandler) Feedback(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var v struct {
		Feedback json.RawMessage `json:"agent_feedback"`
	}
	if !Decode(w, r, &v) {
		return
	}
	if v.Feedback == nil {
		ValidationError(w, map[string]string{"agent_feedback": "agent_feedback is required"})
		return
	}
	var value *string
	if e := json.Unmarshal(v.Feedback, &value); e != nil {
		Error(w, 400, "invalid_body", "The request body is not valid JSON for this endpoint.")
		return
	}
	if e := h.bookings.Feedback(ctxkeys.User(r.Context()), r.PathValue("id"), value); e != nil {
		ServiceError(w, e)
		return
	}
	NoContent(w)
}
