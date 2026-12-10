package service

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/identitycrypto"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
)

type bookingFixture struct {
	b              *model.Booking
	d              *model.BookingDetails
	p              []model.BookingPassenger
	lastPatch      repository.BookingPatch
	lastTest       *model.Booking
	lastTestDocs   []*model.BookingDocument
	lastSourceDocs []repository.SourceDocument
}

func (f *bookingFixture) Create(b *model.Booking, d *model.BookingDetails, p []model.BookingPassenger, documents []*model.BookingDocument) error {
	f.b = b
	f.d = d
	f.p = p
	for _, document := range documents {
		for i := range f.p {
			if document.PassengerID != nil && f.p[i].ID == *document.PassengerID {
				if document.Side == model.DocumentSideFront {
					f.p[i].Documents.Front = true
				} else {
					f.p[i].Documents.Back = true
				}
			}
		}
	}
	return nil
}
func (f *bookingFixture) CreateTest(sourceID string, expectedRevision int64, expectedDocuments []repository.SourceDocument, b *model.Booking, d *model.BookingDetails, p []model.BookingPassenger, documents []*model.BookingDocument) error {
	f.b, f.d, f.p = b, d, p
	f.lastTest = b
	f.lastTestDocs = documents
	f.lastSourceDocs = expectedDocuments
	return nil
}
func (f *bookingFixture) Detail(id string) (*model.Booking, *model.BookingDetails, []model.BookingPassenger, error) {
	if f.b == nil || f.b.ID != id {
		return nil, nil, nil, repository.ErrBookingNotFound
	}
	b := *f.b
	return &b, f.d, f.p, nil
}
func (f *bookingFixture) List(agent *string, c *repository.BookingCursor, limit int) ([]repository.BookingListRow, bool, error) {
	if f.b == nil || (agent != nil && (f.b.AgentID == nil || *f.b.AgentID != *agent)) {
		return nil, false, nil
	}
	return []repository.BookingListRow{{ID: f.b.ID, BookingType: f.b.BookingType, ConfigRevision: f.b.ConfigRevision}}, false, nil
}
func (f *bookingFixture) Update(id string, p repository.BookingPatch) (*model.Booking, *model.BookingDetails, []model.BookingPassenger, error) {
	f.lastPatch = p
	if f.b.ConfigRevision != p.ExpectedRevision {
		return nil, nil, nil, repository.ErrBookingRevisionStale
	}
	if p.Details != nil {
		f.d = p.Details
	}
	if p.Passengers != nil {
		f.p = *p.Passengers
	}
	if p.AgentID != nil {
		f.b.AgentID = p.AgentID
		f.b.AgentFeedback = nil
	}
	if p.BookingType != nil {
		f.b.BookingType = p.BookingType
	}
	f.b.ConfigRevision++
	return f.Detail(id)
}
func (f *bookingFixture) Delete(id string) error { f.b = nil; return nil }
func (f *bookingFixture) SetFeedback(id, agent string, v *string) error {
	if f.b.AgentID == nil || *f.b.AgentID != agent {
		return repository.ErrBookingNotFound
	}
	f.b.AgentFeedback = v
	return nil
}
func TestBookingServiceAssignmentAndIdentity(t *testing.T) {
	cipher, err := identitycrypto.New(base64.StdEncoding.EncodeToString(make([]byte, 32)), "test")
	if err != nil {
		t.Fatal(err)
	}
	adminRole, agentRole := model.RoleAdmin, model.RoleAgent
	admin := &model.User{ID: "admin", Role: &adminRole}
	agent := &model.User{ID: "agent", Role: &agentRole}
	other := &model.User{ID: "other", Role: &agentRole}
	f := &bookingFixture{}
	s := NewBookingService(f, cipher)
	one, zero := 1, 0
	input := CreateBookingInput{Name: "Trip", BookingType: "indian", AgentID: agent.ID, ScheduledAt: "2030-01-01T10:00:00Z", Details: StayInput{CheckIn: "2030-01-02", CheckOut: "2030-01-03", RoomCount: 1, StayID: "stay-1", RoomID: "room-1"}, Passengers: []PassengerInput{{Name: "Synthetic", Gender: "MALE", Age: 30, PaxCategory: "indian", TouristType: "INDIA_SAARC_OCI", Nationality: "India", IDType: "PASSPORT", IDValue: "TEST123"}}, PaxCount: PaxCountsInput{Indian: &one, Foreigner: &zero, SeniorCitizen: &zero, Student: &zero, Children: &zero}}
	// The override is persisted; the service no longer reads staff accounts.
	number := "+919999999999"
	input.Settings.WhatsAppNumber = &number
	input.Settings.EnsureOpenedMinutes = intPtr(15)
	detail, err := s.Create(admin, input)
	if err != nil {
		t.Fatal(err)
	}
	id, pid := detail.Booking.ID, detail.Passengers[0].ID
	if _, err = s.Identity(other, id, pid); !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("other agent identity: %v", err)
	}
	identity, err := s.Identity(agent, id, pid)
	if err != nil || identity.IDValue == nil || *identity.IDValue != "TEST123" || identity.IDType != "PASSPORT" {
		t.Fatalf("identity %v %v", identity, err)
	}
	roster := input.Passengers
	roster[0].ID = pid
	roster[0].IDValue = ""
	roster[0].Name = "Changed"
	updated, err := s.Update(admin, id, UpdateBookingInput{ExpectedRevision: 1, Passengers: &roster, PaxCount: &input.PaxCount})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Passengers[0].ID != pid {
		t.Fatal("passenger ID changed")
	}
	identity, err = s.Identity(agent, id, pid)
	if err != nil || identity.IDValue == nil || *identity.IDValue != "TEST123" {
		t.Fatalf("identity lost: %v %v", identity, err)
	}
	feedback := "Synthetic feedback"
	if err = s.Feedback(agent, id, &feedback); err != nil {
		t.Fatal(err)
	}
	next := other.ID
	if _, err = s.Update(admin, id, UpdateBookingInput{ExpectedRevision: 2, AgentID: &next}); err != nil {
		t.Fatal(err)
	}
	if f.b.AgentFeedback != nil {
		t.Fatal("feedback retained")
	}
	if _, err = s.Identity(agent, id, pid); !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("former agent identity: %v", err)
	}
	if _, err = s.Identity(other, id, pid); err != nil {
		t.Fatal(err)
	}
}

func TestBookingServiceWhatsAppFallback(t *testing.T) {
	adminRole, agentRole := model.RoleAdmin, model.RoleAgent
	admin := &model.User{ID: "admin", Role: &adminRole}
	agent := &model.User{ID: "agent", Role: &agentRole}
	other := &model.User{ID: "other", Role: &agentRole}
	f := &bookingFixture{}
	s := NewBookingService(f, nil)
	number, otherNumber := "+919000000001", "+919000000002"
	booking := &model.Booking{
		ID: "fallback-booking", AgentID: &agent.ID, AgentWhatsAppNumber: &number,
		Status: model.BookingStatusCreated, ConfigRevision: 1, ScheduledAt: time.Now().UTC(),
	}
	if err := f.Create(booking, &model.BookingDetails{BookingID: booking.ID}, nil, nil); err != nil {
		t.Fatal(err)
	}

	detail, err := s.Detail(admin, booking.ID)
	if err != nil || detail.Booking.Settings.WhatsAppNumber == nil || *detail.Booking.Settings.WhatsAppNumber != number {
		t.Fatalf("fallback detail = %#v, %v", detail, err)
	}
	if f.b.Settings.WhatsAppNumber != nil {
		t.Fatal("fallback written into persisted settings")
	}
	wire, err := json.Marshal(detail.Booking)
	if err != nil || strings.Contains(string(wire), "agent_whatsapp_number") {
		t.Fatalf("fallback exposed on the wire: %s %v", wire, err)
	}

	// Reassignment changes the fallback captured with the booking.
	next := other.ID
	if _, _, _, err := f.Update(booking.ID, repository.BookingPatch{ExpectedRevision: 1, AgentID: &next}); err != nil {
		t.Fatal(err)
	}
	f.b.AgentWhatsAppNumber = &otherNumber
	detail, err = s.Detail(admin, booking.ID)
	if err != nil || detail.Booking.Settings.WhatsAppNumber == nil || *detail.Booking.Settings.WhatsAppNumber != otherNumber {
		t.Fatalf("reassigned fallback = %#v, %v", detail, err)
	}

	// An explicit override wins over the dynamic fallback.
	override := "+918000000001"
	f.b.Settings.WhatsAppNumber = &override
	detail, err = s.Detail(admin, booking.ID)
	if err != nil || detail.Booking.Settings.WhatsAppNumber == nil || *detail.Booking.Settings.WhatsAppNumber != override {
		t.Fatalf("override detail = %#v, %v", detail, err)
	}

	// A deleted assignment leaves no fallback and does not read an account.
	f.b.AgentID = nil
	f.b.AgentWhatsAppNumber = nil
	f.b.Settings.WhatsAppNumber = nil
	detail, err = s.Detail(admin, booking.ID)
	if err != nil || detail.Booking.Settings.WhatsAppNumber != nil {
		t.Fatalf("deleted assignment detail = %#v, %v", detail, err)
	}
}

func TestBookingServiceBookingType(t *testing.T) {
	adminRole, agentRole := model.RoleAdmin, model.RoleAgent
	admin := &model.User{ID: "admin", Role: &adminRole}
	agent := &model.User{ID: "agent", Role: &agentRole}
	cipher, err := identitycrypto.New(base64.StdEncoding.EncodeToString(make([]byte, 32)), "test")
	if err != nil {
		t.Fatal(err)
	}
	one, zero := 1, 0
	newInput := func(bookingType string) CreateBookingInput {
		return CreateBookingInput{
			Settings: SettingsInput{EnsureOpenedMinutes: intPtr(15)},
			Name:     "Trip", BookingType: bookingType, AgentID: agent.ID, ScheduledAt: "2030-01-01T10:00:00Z",
			Details:    StayInput{CheckIn: "2030-01-02", CheckOut: "2030-01-03", RoomCount: 1, StayID: "stay-1", RoomID: "room-1"},
			Passengers: []PassengerInput{{Name: "Synthetic", Gender: "MALE", Age: 30, PaxCategory: "indian", TouristType: "INDIA_SAARC_OCI", Nationality: "India", IDType: "PASSPORT", IDValue: "P1234567"}},
			PaxCount:   PaxCountsInput{Indian: &one, Foreigner: &zero, SeniorCitizen: &zero, Student: &zero, Children: &zero},
		}
	}
	assertFieldError := func(err error) {
		t.Helper()
		var fields BookingFieldErrors
		if !errors.As(err, &fields) || fields["booking_type"] == "" {
			t.Fatalf("error = %v, want booking_type field error", err)
		}
	}

	for _, value := range []string{"", "INDIAN"} {
		f := &bookingFixture{}
		s := NewBookingService(f, cipher)
		_, err := s.Create(admin, newInput(value))
		assertFieldError(err)
		if f.b != nil {
			t.Fatalf("invalid create %q stored a booking: %#v", value, f.b)
		}
	}

	// A foreigner booking type is independent of an Indian passenger roster.
	f := &bookingFixture{}
	s := NewBookingService(f, cipher)
	detail, err := s.Create(admin, newInput("foreigner"))
	if err != nil {
		t.Fatal(err)
	}
	if detail.Booking.BookingType == nil || *detail.Booking.BookingType != model.BookingTypeForeigner {
		t.Fatalf("created booking type = %#v, want foreigner", detail.Booking.BookingType)
	}
	if detail.PaxCount.Indian != 1 {
		t.Fatalf("pax_count.indian = %d, want 1", detail.PaxCount.Indian)
	}
	id := detail.Booking.ID

	// Explicit empty (null-equivalent) on update is rejected without a revision bump.
	empty := ""
	_, err = s.Update(admin, id, UpdateBookingInput{ExpectedRevision: 1, BookingType: &empty})
	assertFieldError(err)
	if f.b.ConfigRevision != 1 {
		t.Fatalf("revision after rejected update = %d, want 1", f.b.ConfigRevision)
	}

	// A nil update preserves the stored type.
	name := "Renamed"
	updated, err := s.Update(admin, id, UpdateBookingInput{ExpectedRevision: 1, Name: &name})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Booking.BookingType == nil || *updated.Booking.BookingType != model.BookingTypeForeigner {
		t.Fatalf("booking type after nil update = %#v, want preserved foreigner", updated.Booking.BookingType)
	}
	for _, change := range f.lastPatch.Changes {
		if change.Field == "booking_type" {
			t.Fatalf("nil update recorded a booking_type change: %+v", f.lastPatch.Changes)
		}
	}

	// Changing the type is a revisioned, attributed update.
	indian := "indian"
	updated, err = s.Update(admin, id, UpdateBookingInput{ExpectedRevision: 2, BookingType: &indian})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Booking.BookingType == nil || *updated.Booking.BookingType != model.BookingTypeIndian || updated.Booking.ConfigRevision != 3 {
		t.Fatalf("booking type after update = %#v revision %d, want indian revision 3", updated.Booking.BookingType, updated.Booking.ConfigRevision)
	}
	found := false
	for _, change := range f.lastPatch.Changes {
		if change.Field == "booking_type" && change.Operation == "update" {
			found = true
		}
	}
	if !found {
		t.Fatalf("changes = %+v, want a booking_type update", f.lastPatch.Changes)
	}

	// A legacy booking with no stored type stays unset on a nil update.
	legacy := &bookingFixture{}
	legacyService := NewBookingService(legacy, nil)
	legacyBooking := &model.Booking{
		ID: "legacy-booking", Name: "Legacy", AgentID: &agent.ID, CreatedByAdminID: admin.ID,
		Status: model.BookingStatusCreated, ConfigRevision: 1, ScheduledAt: time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC),
	}
	if err := legacy.Create(legacyBooking, &model.BookingDetails{BookingID: legacyBooking.ID}, nil, nil); err != nil {
		t.Fatal(err)
	}
	legacyName := "Renamed legacy"
	legacyDetail, err := legacyService.Update(admin, legacyBooking.ID, UpdateBookingInput{ExpectedRevision: 1, Name: &legacyName})
	if err != nil {
		t.Fatal(err)
	}
	if legacyDetail.Booking.BookingType != nil || legacy.b.BookingType != nil {
		t.Fatalf("legacy booking type = %#v / %#v, want nil", legacyDetail.Booking.BookingType, legacy.b.BookingType)
	}
}

func TestBookingServiceLegacyUpdateWithoutEnsureOpened(t *testing.T) {
	adminRole, agentRole := model.RoleAdmin, model.RoleAgent
	admin := &model.User{ID: "admin", Role: &adminRole}
	agent := &model.User{ID: "agent", Role: &agentRole}
	f := &bookingFixture{}
	s := NewBookingService(f, nil)
	legacy := &model.Booking{
		ID: "legacy", Name: "Legacy", AgentID: &agent.ID, CreatedByAdminID: admin.ID,
		Status: model.BookingStatusCreated, ConfigRevision: 1, ScheduledAt: time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC),
		Settings: model.BookingSettings{OTPPath: model.OTPPathFresh},
	}
	if err := f.Create(legacy, &model.BookingDetails{BookingID: legacy.ID}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Update(admin, legacy.ID, UpdateBookingInput{ExpectedRevision: 1, Settings: &SettingsInput{BookingAlertMinutes: intPtr(5)}}); err != nil {
		t.Fatalf("legacy update without ensure_opened_minutes: %v", err)
	}
	if f.lastPatch.Settings == nil || f.lastPatch.Settings.EnsureOpenedMinutes != nil {
		t.Fatalf("patched settings = %#v, want ensure_opened_minutes nil", f.lastPatch.Settings)
	}
}

func TestBookingServiceCreateRequiresEnsureOpened(t *testing.T) {
	adminRole, agentRole := model.RoleAdmin, model.RoleAgent
	admin := &model.User{ID: "admin", Role: &adminRole}
	agent := &model.User{ID: "agent", Role: &agentRole}
	one, zero := 1, 0
	s := NewBookingService(&bookingFixture{}, nil)
	_, err := s.Create(admin, CreateBookingInput{
		Name: "Trip", BookingType: "indian", AgentID: agent.ID, ScheduledAt: "2030-01-01T10:00:00Z",
		Details:    StayInput{CheckIn: "2030-01-02", CheckOut: "2030-01-03", RoomCount: 1, StayID: "stay-1", RoomID: "room-1"},
		Passengers: []PassengerInput{{Name: "Synthetic", Gender: "MALE", Age: 30, PaxCategory: "indian", TouristType: "INDIA_SAARC_OCI", Nationality: "India", IDType: "PASSPORT", IDValue: "TEST123"}},
		PaxCount:   PaxCountsInput{Indian: &one, Foreigner: &zero, SeniorCitizen: &zero, Student: &zero, Children: &zero},
	})
	var fields BookingFieldErrors
	if !errors.As(err, &fields) || fields["settings.ensure_opened_minutes"] != "ensure_opened_minutes is required" {
		t.Fatalf("create without ensure_opened_minutes error = %v, want required field error", err)
	}
}
