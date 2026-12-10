package api

import (
	"encoding/json"
	"net/http"
	"strconv"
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
	JSON(w, 200, struct {
		Nationalities []string `json:"nationalities"`
	}{v})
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
func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	var v bookingWrite
	if !Decode(w, r, &v) {
		return
	}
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
	d, e := h.bookings.Create(ctxkeys.User(r.Context()), service.CreateBookingInput{Name: *v.Name, AgentID: *v.AgentID, BookingType: bookingType, ScheduledAt: *v.ScheduledAt, Settings: *v.Settings, Details: *v.Details, PaxCount: *v.PaxCount, Passengers: p})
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
