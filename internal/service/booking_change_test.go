package service

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/identitycrypto"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
)

func changeTestCipher(t *testing.T) *identitycrypto.Cipher {
	t.Helper()
	cipher, err := identitycrypto.New(base64.StdEncoding.EncodeToString(make([]byte, 32)), "test")
	if err != nil {
		t.Fatal(err)
	}
	return cipher
}

func changeAdmin() *model.User {
	role := model.RoleAdmin
	return &model.User{ID: "admin-1", Role: &role}
}

func changeCounts(indian int) PaxCountsInput {
	zero := 0
	return PaxCountsInput{Indian: &indian, Foreigner: &zero, SeniorCitizen: &zero, Student: &zero, Children: &zero}
}

// seedChangeBooking persists one revision-1 booking with a single passenger.
func seedChangeBooking(t *testing.T, cipher *identitycrypto.Cipher, f *bookingFixture) *model.Booking {
	t.Helper()
	agent := "agent-a"
	scheduled, _ := time.Parse(time.RFC3339, "2030-01-01T10:00:00Z")
	checkIn, _ := time.Parse("2006-01-02", "2030-01-02")
	checkOut, _ := time.Parse("2006-01-02", "2030-01-03")
	b := &model.Booking{
		ID: "booking-1", Name: "Trip", AgentID: &agent, CreatedByAdminID: "admin-1",
		Status: model.BookingStatusCreated, ScheduledAt: scheduled,
		Settings:       model.BookingSettings{OTPPath: model.OTPPathFresh},
		ConfigRevision: 1, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	d := &model.BookingDetails{BookingID: b.ID, CheckIn: checkIn, CheckOut: checkOut, RoomCount: 1, StayID: "stay-1", RoomID: "room-1"}
	enc, key, err := cipher.Encrypt(b.ID, "passenger-1", "PASSPORT", "TEST123")
	if err != nil {
		t.Fatal(err)
	}
	p := []model.BookingPassenger{{
		ID: "passenger-1", BookingID: b.ID, Position: 1, Name: "Old Name",
		Gender: model.Gender("MALE"), Age: 30, PaxCategory: model.PaxCategory("indian"),
		TouristType: model.TouristType("INDIA_SAARC_OCI"), Nationality: "India",
		IDType: model.IDType("PASSPORT"), IDValueEncrypted: &enc, IDValueKeyID: &key,
	}}
	if err := f.Create(b, d, p, nil); err != nil {
		t.Fatal(err)
	}
	return b
}

func baseRosterInput(id, name, idValue string) PassengerInput {
	return PassengerInput{
		ID: id, Name: name, Gender: "MALE", Age: 30, PaxCategory: "indian",
		TouristType: "INDIA_SAARC_OCI", Nationality: "India", IDType: "PASSPORT", IDValue: idValue,
	}
}

func changeByField(changes []model.BookingChange) map[string]model.BookingChange {
	out := make(map[string]model.BookingChange, len(changes))
	for _, c := range changes {
		out[c.Field] = c
	}
	return out
}

func decryptChangeName(t *testing.T, cipher *identitycrypto.Cipher, bookingID string, c model.BookingChange, which string) string {
	t.Helper()
	var ciphertext *string
	if which == "old" {
		ciphertext = c.OldNameEncrypted
	} else {
		ciphertext = c.NewNameEncrypted
	}
	if ciphertext == nil || c.NameKeyID == nil {
		t.Fatalf("%s name ciphertext missing in %+v", which, c)
	}
	plain, err := cipher.Decrypt(bookingID, c.PassengerID, bookingChangeNameContext, *ciphertext, *c.NameKeyID)
	if err != nil {
		t.Fatalf("decrypt %s name: %v", which, err)
	}
	return plain
}

func TestBookingChangeRename(t *testing.T) {
	cipher := changeTestCipher(t)
	admin := changeAdmin()
	f := &bookingFixture{}
	b := seedChangeBooking(t, cipher, f)
	s := NewBookingService(f, cipher)

	roster := []PassengerInput{baseRosterInput("passenger-1", "New Name", "")}
	counts := changeCounts(1)
	if _, err := s.Update(admin, b.ID, UpdateBookingInput{ExpectedRevision: 1, Passengers: &roster, PaxCount: &counts}); err != nil {
		t.Fatal(err)
	}

	if f.lastPatch.Actor != (model.ChangeActor{ID: admin.ID, Role: model.RoleAdmin}) {
		t.Fatalf("actor = %+v", f.lastPatch.Actor)
	}
	if len(f.lastPatch.Changes) != 1 {
		t.Fatalf("changes = %+v", f.lastPatch.Changes)
	}
	c := f.lastPatch.Changes[0]
	if c.Field != "passengers.passenger-1.name" || c.Operation != "update" || c.PassengerID != "passenger-1" {
		t.Fatalf("change = %+v", c)
	}
	if c.OldNameEncrypted == nil || c.NewNameEncrypted == nil || c.NameKeyID == nil {
		t.Fatalf("name ciphertext missing in %+v", c)
	}
	if got := decryptChangeName(t, cipher, b.ID, c, "old"); got != "Old Name" {
		t.Fatalf("old name = %q", got)
	}
	if got := decryptChangeName(t, cipher, b.ID, c, "new"); got != "New Name" {
		t.Fatalf("new name = %q", got)
	}
	if strings.Contains(*c.OldNameEncrypted, "Old Name") || strings.Contains(*c.NewNameEncrypted, "New Name") {
		t.Fatal("plaintext stored in name ciphertext")
	}
}

func TestBookingChangeOTPPath(t *testing.T) {
	cipher := changeTestCipher(t)
	admin := changeAdmin()
	f := &bookingFixture{}
	b := seedChangeBooking(t, cipher, f)
	s := NewBookingService(f, cipher)

	path := string(model.OTPPathReuse)
	in := UpdateBookingInput{ExpectedRevision: 1, Settings: &SettingsInput{OTPPath: &path}}
	if _, err := s.Update(admin, b.ID, in); err != nil {
		t.Fatal(err)
	}
	c := changeByField(f.lastPatch.Changes)
	if got := c["settings.otp_path"]; got.Operation != "update" {
		t.Fatalf("otp_path change = %+v, want one update", f.lastPatch.Changes)
	}
	if len(f.lastPatch.Changes) != 1 {
		t.Fatalf("changes = %+v, want only otp_path", f.lastPatch.Changes)
	}
}

func TestBookingChangeAddRemove(t *testing.T) {
	cipher := changeTestCipher(t)
	admin := changeAdmin()
	f := &bookingFixture{}
	b := seedChangeBooking(t, cipher, f)
	f.p[0].Documents = model.PassengerDocuments{Front: true}
	s := NewBookingService(f, cipher)

	roster := []PassengerInput{baseRosterInput("", "Newcomer", "NEW999")}
	counts := changeCounts(1)
	if _, err := s.Update(admin, b.ID, UpdateBookingInput{ExpectedRevision: 1, Passengers: &roster, PaxCount: &counts}); err != nil {
		t.Fatal(err)
	}

	if len(f.lastPatch.Changes) != 3 {
		t.Fatalf("changes = %+v", f.lastPatch.Changes)
	}
	if len(f.p) != 1 || f.p[0].ID == "passenger-1" {
		t.Fatalf("roster = %+v", f.p)
	}
	newID := f.p[0].ID
	byField := changeByField(f.lastPatch.Changes)

	removed, ok := byField["passengers.passenger-1"]
	if !ok || removed.Operation != "delete" || removed.PassengerID != "passenger-1" {
		t.Fatalf("delete change = %+v", f.lastPatch.Changes)
	}
	if removed.OldNameEncrypted == nil || removed.NewNameEncrypted != nil {
		t.Fatalf("delete ciphertext = %+v", removed)
	}
	if got := decryptChangeName(t, cipher, b.ID, removed, "old"); got != "Old Name" {
		t.Fatalf("deleted old name = %q", got)
	}
	dropped, ok := byField["passengers.passenger-1.documents.FRONT"]
	if !ok || dropped.Operation != "delete" || dropped.PassengerID != "passenger-1" {
		t.Fatalf("dropped document = %+v", f.lastPatch.Changes)
	}

	added, ok := byField["passengers."+newID]
	if !ok || added.Operation != "create" || added.PassengerID != newID {
		t.Fatalf("create change = %+v", f.lastPatch.Changes)
	}
	if added.NewNameEncrypted == nil || added.OldNameEncrypted != nil {
		t.Fatalf("create ciphertext = %+v", added)
	}
	if got := decryptChangeName(t, cipher, b.ID, added, "new"); got != "Newcomer" {
		t.Fatalf("created new name = %q", got)
	}
}

func TestBookingChangeMarkers(t *testing.T) {
	cipher := changeTestCipher(t)
	admin := changeAdmin()
	f := &bookingFixture{}
	b := seedChangeBooking(t, cipher, f)
	f.p[0].Documents = model.PassengerDocuments{Front: true, Back: true}
	s := NewBookingService(f, cipher)

	name, scheduled := "Renamed Trip", "2030-02-01T10:00:00Z"
	alert := 30
	roster := []PassengerInput{baseRosterInput("passenger-1", "Old Name", "NEW456")}
	counts := changeCounts(1)
	_, err := s.Update(admin, b.ID, UpdateBookingInput{
		ExpectedRevision: 1,
		Name:             &name,
		ScheduledAt:      &scheduled,
		Settings:         &SettingsInput{BookingAlertMinutes: &alert},
		Details:          &StayInput{CheckIn: "2030-01-02", CheckOut: "2030-01-03", RoomCount: 2, StayID: "stay-1", RoomID: "room-1"},
		Passengers:       &roster,
		PaxCount:         &counts,
	})
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"name", "scheduled_at", "details.room_count", "settings.booking_alert_minutes",
		"passengers.passenger-1.id_value",
		"passengers.passenger-1.documents.FRONT", "passengers.passenger-1.documents.BACK",
	}
	byField := changeByField(f.lastPatch.Changes)
	if len(f.lastPatch.Changes) != len(want) {
		t.Fatalf("changes = %+v", f.lastPatch.Changes)
	}
	for _, field := range want {
		c, ok := byField[field]
		if !ok {
			t.Fatalf("missing %s in %+v", field, f.lastPatch.Changes)
		}
		if c.OldNameEncrypted != nil || c.NewNameEncrypted != nil || c.NameKeyID != nil {
			t.Fatalf("%s carries name ciphertext: %+v", field, c)
		}
	}
}

func TestBookingChangeNoop(t *testing.T) {
	cipher := changeTestCipher(t)
	admin := changeAdmin()
	f := &bookingFixture{}
	b := seedChangeBooking(t, cipher, f)
	s := NewBookingService(f, cipher)

	name, scheduled := "Trip", "2030-01-01T10:00:00Z"
	roster := []PassengerInput{baseRosterInput("passenger-1", "Old Name", "")}
	counts := changeCounts(1)
	if _, err := s.Update(admin, b.ID, UpdateBookingInput{
		ExpectedRevision: 1, Name: &name, ScheduledAt: &scheduled, Passengers: &roster, PaxCount: &counts,
	}); err != nil {
		t.Fatal(err)
	}
	if len(f.lastPatch.Changes) != 0 {
		t.Fatalf("changes = %+v", f.lastPatch.Changes)
	}
}

func TestBookingChangeReassignmentClearsFeedback(t *testing.T) {
	cipher := changeTestCipher(t)
	admin := changeAdmin()
	f := &bookingFixture{}
	b := seedChangeBooking(t, cipher, f)
	feedback := "Synthetic feedback"
	b.AgentFeedback = &feedback
	s := NewBookingService(f, cipher)

	next := "agent-b"
	if _, err := s.Update(admin, b.ID, UpdateBookingInput{ExpectedRevision: 1, AgentID: &next}); err != nil {
		t.Fatal(err)
	}

	byField := changeByField(f.lastPatch.Changes)
	if len(f.lastPatch.Changes) != 2 {
		t.Fatalf("changes = %+v", f.lastPatch.Changes)
	}
	agent, ok := byField["agent_id"]
	if !ok || agent.Operation != "update" {
		t.Fatalf("agent_id change = %+v", f.lastPatch.Changes)
	}
	cleared, ok := byField["agent_feedback"]
	if !ok || cleared.Operation != "clear" {
		t.Fatalf("agent_feedback change = %+v", f.lastPatch.Changes)
	}
	if cleared.OldNameEncrypted != nil || cleared.NewNameEncrypted != nil || cleared.NameKeyID != nil {
		t.Fatalf("feedback carries name ciphertext: %+v", cleared)
	}
}

type pruneSpy struct {
	calls  int
	before time.Time
	limit  int
}

func (s *pruneSpy) List(bookingID string, beforeID int64, limit int) ([]model.BookingChangeEvent, bool, error) {
	return nil, false, nil
}

func (s *pruneSpy) Prune(before time.Time, limit int) (int64, error) {
	s.calls++
	s.before = before
	s.limit = limit
	return 0, nil
}

func TestBookingChangeRetention(t *testing.T) {
	spy := &pruneSpy{}
	s := NewBookingService(nil, nil)
	s.UseChangeHistory(spy)
	if err := s.CleanupChangeHistory(10); err != nil {
		t.Fatal(err)
	}
	if spy.calls != 1 || spy.limit != 10 {
		t.Fatalf("prune calls = %d limit = %d", spy.calls, spy.limit)
	}
	want := time.Now().Add(-model.AdminAuditRetention)
	if d := spy.before.Sub(want); d < -10*time.Second || d > 10*time.Second {
		t.Fatalf("cutoff = %v, want within 10s of %v", spy.before, want)
	}

	bare := NewBookingService(nil, nil)
	if err := bare.CleanupChangeHistory(10); err != nil {
		t.Fatalf("nil repository: %v", err)
	}
}

var _ repository.BookingChangeRepository = (*pruneSpy)(nil)
