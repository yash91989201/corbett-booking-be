package service

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/identitycrypto"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
)

type testRunFixture struct {
	service   *BookingService
	bookings  *bookingFixture
	documents *documentFixture
	storage   *documentStorage
	admin     *model.User
	agent     *model.User
	other     *model.User
	cipher    *identitycrypto.Cipher
}

func newTestRunFixture(t *testing.T) *testRunFixture {
	t.Helper()
	cipher, err := identitycrypto.New("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", "test")
	if err != nil {
		t.Fatal(err)
	}
	adminRole, agentRole := model.RoleAdmin, model.RoleAgent
	admin := &model.User{ID: "admin", Role: &adminRole}
	agent := &model.User{ID: "agent", Role: &agentRole}
	other := &model.User{ID: "other", Role: &agentRole}
	agentID := agent.ID
	start := time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)
	end := time.Date(2030, 1, 1, 9, 30, 0, 0, time.UTC)
	payment := string(model.PaymentTypeUPI)
	bookingType := model.BookingTypeIndian
	source := &model.Booking{
		ID: "source", Name: "Source", AgentID: &agentID, CreatedByAdminID: admin.ID,
		Kind: model.BookingKindReal, Status: model.BookingStatusCreated,
		BookingType: &bookingType, ScheduledAt: time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC),
		Settings:       model.BookingSettings{PaymentType: &payment, AutoTriggerStartAt: &start, AutoTriggerEndAt: &end, OTPPath: model.OTPPathFresh},
		ConfigRevision: 1, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	details := &model.BookingDetails{
		BookingID: "source", CheckIn: time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC),
		CheckOut:  time.Date(2030, 1, 3, 0, 0, 0, 0, time.UTC),
		RoomCount: 1, StayID: "stay", RoomID: "room",
	}
	encrypted, keyID, err := cipher.Encrypt("source", "source-p1", string(model.IDTypePassport), "TEST123")
	if err != nil {
		t.Fatal(err)
	}
	passengers := []model.BookingPassenger{{
		ID: "source-p1", BookingID: "source", Position: 1, Name: "Asha",
		Gender: model.GenderFemale, Age: 30, PaxCategory: model.PaxCategoryIndian,
		TouristType: model.TouristTypeIndiaSAARCOCI, Nationality: "India",
		IDType: model.IDTypePassport, IDValueEncrypted: &encrypted, IDValueKeyID: &keyID,
	}}
	bookings := &bookingFixture{b: source, d: details, p: passengers}
	documents := newDocumentFixture()
	storage := newDocumentStorage()
	image := []byte("source-image")
	if err := storage.Save("source-doc-key", bytes.NewReader(image)); err != nil {
		t.Fatal(err)
	}
	passengerID := "source-p1"
	documents.attached[documentKey(passengerID, model.DocumentSideFront)] = &model.BookingDocument{
		ID: "source-doc", PassengerID: &passengerID, Side: model.DocumentSideFront,
		ObjectKey: "source-doc-key", MediaType: "image/png", Size: int64(len(image)),
		State: model.DocumentStateAttached,
	}
	service := NewBookingService(bookings, cipher)
	service.UseDocuments(documents, storage)
	return &testRunFixture{
		service: service, bookings: bookings, documents: documents, storage: storage,
		admin: admin, agent: agent, other: other, cipher: cipher,
	}
}

func (f *testRunFixture) input() CreateTestBookingInput {
	return CreateTestBookingInput{
		ExpectedRevision: 1, ScheduledAt: "2030-01-01T09:00:00Z",
		CheckIn: "2029-12-30", CheckOut: "2029-12-31",
	}
}

func TestBookingServiceCreateTestCopiesAndShifts(t *testing.T) {
	f := newTestRunFixture(t)
	detail, err := f.service.CreateTest(f.admin, "source", f.input())
	if err != nil {
		t.Fatalf("CreateTest() error = %v", err)
	}
	test := f.bookings.lastTest
	if test == nil || test.Kind != model.BookingKindTest || test.SourceBookingID == nil || *test.SourceBookingID != "source" {
		t.Fatalf("created test = %#v", test)
	}
	if test.AgentID == nil || *test.AgentID != f.agent.ID || test.CreatedByAdminID != f.admin.ID ||
		test.Status != model.BookingStatusCreated || test.ConfigRevision != 1 {
		t.Fatalf("created test metadata = %#v", test)
	}
	wantAt := time.Date(2030, 1, 1, 9, 0, 0, 0, time.UTC)
	if !test.ScheduledAt.Equal(wantAt) {
		t.Fatalf("scheduled_at = %s", test.ScheduledAt)
	}
	if test.Settings.AutoTriggerStartAt == nil || !test.Settings.AutoTriggerStartAt.Equal(wantAt.Add(-time.Hour)) ||
		test.Settings.AutoTriggerEndAt == nil || !test.Settings.AutoTriggerEndAt.Equal(wantAt.Add(-30*time.Minute)) {
		t.Fatalf("trigger settings = %#v", test.Settings)
	}
	if len(detail.Passengers) != 1 || !detail.Passengers[0].Documents.Front {
		t.Fatalf("response passengers = %#v", detail.Passengers)
	}
	copied := f.bookings.p[0]
	if copied.ID == "source-p1" || copied.BookingID != test.ID || copied.IDValueEncrypted == nil || copied.IDValueKeyID == nil {
		t.Fatalf("copied passenger = %#v", copied)
	}
	value, err := f.cipher.Decrypt(test.ID, copied.ID, string(copied.IDType), *copied.IDValueEncrypted, *copied.IDValueKeyID)
	if err != nil || value != "TEST123" {
		t.Fatalf("copied identity = %q, %v", value, err)
	}
	if len(f.bookings.lastTestDocs) != 1 || len(f.bookings.lastSourceDocs) != 1 ||
		f.bookings.lastSourceDocs[0].ID != "source-doc" {
		t.Fatalf("documents = %#v, source = %#v", f.bookings.lastTestDocs, f.bookings.lastSourceDocs)
	}
	staged := f.bookings.lastTestDocs[0]
	if staged.PassengerID == nil || *staged.PassengerID != copied.ID {
		t.Fatalf("staged document = %#v", staged)
	}
	body, err := f.storage.Open(staged.ObjectKey)
	if err != nil {
		t.Fatalf("open copied object: %v", err)
	}
	data := make([]byte, len("source-image"))
	if _, err := body.Read(data); err != nil {
		t.Fatalf("read copied object: %v", err)
	}
	_ = body.Close()
	if string(data) != "source-image" {
		t.Fatalf("copied bytes = %q", data)
	}
}

func TestBookingServiceCreateTestValidationAndRollback(t *testing.T) {
	t.Run("admin only", func(t *testing.T) {
		f := newTestRunFixture(t)
		if _, err := f.service.CreateTest(f.agent, "source", f.input()); !errors.Is(err, ErrBookingPermission) {
			t.Fatalf("agent CreateTest error = %v", err)
		}
	})
	t.Run("stale revision", func(t *testing.T) {
		f := newTestRunFixture(t)
		in := f.input()
		in.ExpectedRevision = 2
		if _, err := f.service.CreateTest(f.admin, "source", in); !errors.Is(err, repository.ErrBookingRevisionStale) {
			t.Fatalf("stale CreateTest error = %v", err)
		}
	})
	t.Run("test source", func(t *testing.T) {
		f := newTestRunFixture(t)
		f.bookings.b.Kind = model.BookingKindTest
		sourceID := "source"
		f.bookings.b.SourceBookingID = &sourceID
		if _, err := f.service.CreateTest(f.admin, "source", f.input()); !errors.Is(err, repository.ErrBookingInvalidTestSource) {
			t.Fatalf("test source error = %v", err)
		}
	})
	t.Run("less than 30 minutes before", func(t *testing.T) {
		f := newTestRunFixture(t)
		in := f.input()
		in.ScheduledAt = "2030-01-01T09:31:00Z"
		_, err := f.service.CreateTest(f.admin, "source", in)
		var fields BookingFieldErrors
		if !errors.As(err, &fields) || fields["scheduled_at"] == "" {
			t.Fatalf("late schedule error = %v", err)
		}
	})
	t.Run("stay reaches real check-in", func(t *testing.T) {
		f := newTestRunFixture(t)
		in := f.input()
		in.CheckIn = "2030-01-01"
		in.CheckOut = "2030-01-02"
		_, err := f.service.CreateTest(f.admin, "source", in)
		var fields BookingFieldErrors
		if !errors.As(err, &fields) || fields["check_out"] == "" {
			t.Fatalf("late stay error = %v", err)
		}
	})
	t.Run("missing agent", func(t *testing.T) {
		f := newTestRunFixture(t)
		f.bookings.b.AgentID = nil
		_, err := f.service.CreateTest(f.admin, "source", f.input())
		var fields BookingFieldErrors
		if !errors.As(err, &fields) || fields["agent_id"] == "" {
			t.Fatalf("missing agent error = %v", err)
		}
	})
	t.Run("agent override", func(t *testing.T) {
		f := newTestRunFixture(t)
		in := f.input()
		in.AgentID = f.other.ID
		if _, err := f.service.CreateTest(f.admin, "source", in); err != nil {
			t.Fatalf("override CreateTest error = %v", err)
		}
		if f.bookings.lastTest.AgentID == nil || *f.bookings.lastTest.AgentID != f.other.ID {
			t.Fatalf("override assignment = %#v", f.bookings.lastTest.AgentID)
		}
	})
	t.Run("storage rollback", func(t *testing.T) {
		f := newTestRunFixture(t)
		f.storage.failSaves = 1
		if _, err := f.service.CreateTest(f.admin, "source", f.input()); err == nil {
			t.Fatal("CreateTest succeeded without storage")
		}
		if f.bookings.lastTest != nil {
			t.Fatalf("booking committed: %#v", f.bookings.lastTest)
		}
		if len(f.documents.staged) != 0 {
			t.Fatalf("staged documents remain: %d", len(f.documents.staged))
		}
	})
}
