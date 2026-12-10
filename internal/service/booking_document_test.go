package service

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/testutil"
)

type documentFixture struct {
	staged      map[string]*model.BookingDocument
	attached    map[string]*model.BookingDocument
	candidates  []model.BookingDocument
	deleted     []string
	finalizeErr error
}

func newDocumentFixture() *documentFixture {
	return &documentFixture{
		staged:   map[string]*model.BookingDocument{},
		attached: map[string]*model.BookingDocument{},
	}
}

func documentKey(passengerID string, side model.DocumentSide) string {
	return passengerID + "|" + string(side)
}

func (f *documentFixture) Stage(document *model.BookingDocument) error {
	document.ObjectKey = "booking-documents/" + document.ID + "/" + string(document.Side)
	f.staged[document.ID] = document
	return nil
}

func (f *documentFixture) Finalize(bookingID, documentID, passengerID string, expectedRevision int64, identity repository.PassengerIdentity, _ model.ChangeActor) error {
	if f.finalizeErr != nil {
		return f.finalizeErr
	}
	document, ok := f.staged[documentID]
	if !ok {
		return repository.ErrDocumentNotFound
	}
	key := documentKey(passengerID, document.Side)
	if previous, ok := f.attached[key]; ok {
		f.candidates = append(f.candidates, *previous)
	}
	document.PassengerID = &passengerID
	document.State = model.DocumentStateAttached
	f.attached[key] = document
	delete(f.staged, documentID)
	return nil
}

func (f *documentFixture) Detach(bookingID, passengerID string, side model.DocumentSide, expectedRevision int64, _ model.ChangeActor) error {
	key := documentKey(passengerID, side)
	document, ok := f.attached[key]
	if !ok {
		return repository.ErrDocumentNotFound
	}
	delete(f.attached, key)
	f.candidates = append(f.candidates, *document)
	return nil
}

func (f *documentFixture) Get(bookingID, passengerID string, side model.DocumentSide) (*model.BookingDocument, error) {
	document, ok := f.attached[documentKey(passengerID, side)]
	if !ok {
		return nil, repository.ErrDocumentNotFound
	}
	return document, nil
}

func (f *documentFixture) List(bookingID string) ([]model.BookingDocument, error) {
	documents := []model.BookingDocument{}
	for _, document := range f.attached {
		if document.PassengerID != nil {
			documents = append(documents, *document)
		}
	}
	return documents, nil
}

func (f *documentFixture) CleanupCandidates(time.Time, int) ([]model.BookingDocument, error) {
	return append([]model.BookingDocument(nil), f.candidates...), nil
}

func (f *documentFixture) ClaimCandidate(id string, before time.Time) (string, bool, error) {
	if document, ok := f.staged[id]; ok {
		if document.ExpiresAt != nil && !document.ExpiresAt.Before(before) {
			return "", false, nil
		}
		document.State = model.DocumentStateDetached
		document.ExpiresAt = nil
		f.candidates = append(f.candidates, *document)
		delete(f.staged, id)
		return document.ObjectKey, true, nil
	}
	for _, candidate := range f.candidates {
		if candidate.ID == id {
			return candidate.ObjectKey, true, nil
		}
	}
	return "", false, nil
}

func (f *documentFixture) DeleteCandidate(id string) error {
	f.deleted = append(f.deleted, id)
	delete(f.staged, id)
	kept := f.candidates[:0]
	for _, candidate := range f.candidates {
		if candidate.ID != id {
			kept = append(kept, candidate)
		}
	}
	f.candidates = kept
	return nil
}

type documentStorage struct {
	*testutil.MemoryStorage
	failDeletes int
	failSaves   int
}

func newDocumentStorage() *documentStorage {
	return &documentStorage{MemoryStorage: testutil.NewMemoryStorage()}
}

func (s *documentStorage) Save(path string, file io.Reader) error {
	if s.failSaves > 0 {
		s.failSaves--
		return errors.New("storage unavailable")
	}
	return s.MemoryStorage.Save(path, file)
}

func (s *documentStorage) Delete(path string) error {
	if s.failDeletes > 0 {
		s.failDeletes--
		return errors.New("storage unavailable")
	}
	return s.MemoryStorage.Delete(path)
}

func pngBytesImage(t *testing.T, width, height int) []byte {
	t.Helper()
	value := image.NewRGBA(image.Rect(0, 0, width, height))
	value.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, value); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func pngImage(t *testing.T, width, height int) []byte {
	data := pngBytesImage(t, width, height)
	for len(data) < MinDocumentBytes {
		data = append(data, 0)
	}
	return data
}

func jpegImage(t *testing.T) []byte {
	t.Helper()
	value := image.NewRGBA(image.Rect(0, 0, 8, 8))
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, value, nil); err != nil {
		t.Fatal(err)
	}
	data := buffer.Bytes()
	for len(data) < MinDocumentBytes {
		data = append(data, 0)
	}
	return data
}

func documentTestService(t *testing.T, idType model.IDType) (*BookingService, *bookingFixture, *documentFixture, *documentStorage, *model.User, *model.User) {
	t.Helper()
	adminRole, agentRole := model.RoleAdmin, model.RoleAgent
	admin := &model.User{ID: "admin", Role: &adminRole}
	agent := &model.User{ID: "agent", Role: &agentRole}
	agentID := agent.ID
	bookings := &bookingFixture{
		b: &model.Booking{ID: "booking-1", AgentID: &agentID, Status: model.BookingStatusCreated, ConfigRevision: 1},
		d: &model.BookingDetails{},
		p: []model.BookingPassenger{{
			ID: "passenger-1", BookingID: "booking-1", Position: 1, Name: "Synthetic",
			Gender: model.GenderMale, Age: 30, PaxCategory: model.PaxCategoryIndian,
			TouristType: model.TouristTypeIndiaSAARCOCI, Nationality: "India", IDType: idType,
		}},
	}
	documents := newDocumentFixture()
	storage := newDocumentStorage()
	service := NewBookingService(bookings, nil)
	service.UseDocuments(documents, storage)
	return service, bookings, documents, storage, admin, agent
}

func TestBookingServiceDocumentUploadReadAndDelete(t *testing.T) {
	service, _, documents, storage, admin, agent := documentTestService(t, model.IDTypePassport)
	image := pngImage(t, 8, 8)

	if err := service.PutDocument(admin, "booking-1", "passenger-1", "FRONT", "image/png", image); err != nil {
		t.Fatalf("PutDocument() error = %v", err)
	}
	if len(documents.attached) != 1 || len(documents.staged) != 0 {
		t.Fatalf("staged = %d attached = %d", len(documents.staged), len(documents.attached))
	}
	if err := service.PutDocument(admin, "booking-1", "passenger-1", "BACK", "image/jpeg", jpegImage(t)); err != nil {
		t.Fatalf("PutDocument(BACK) error = %v", err)
	}
	content, err := service.GetDocument(agent, "booking-1", "passenger-1", "FRONT")
	if err != nil {
		t.Fatalf("GetDocument() error = %v", err)
	}
	data, err := io.ReadAll(content.Body)
	_ = content.Body.Close()
	if err != nil || !bytes.Equal(data, image) || content.MediaType != "image/png" || content.Size != int64(len(image)) {
		t.Fatalf("content = %+v, %v", content, err)
	}
	if _, err := service.GetDocument(admin, "booking-1", "passenger-1", "MIDDLE"); !errors.Is(err, repository.ErrDocumentNotFound) {
		t.Fatalf("invalid side error = %v", err)
	}
	front := documents.attached[documentKey("passenger-1", model.DocumentSideFront)].ID
	if err := service.DeleteDocument(admin, "booking-1", "passenger-1", "FRONT"); err != nil {
		t.Fatalf("DeleteDocument() error = %v", err)
	}
	if _, err := service.GetDocument(agent, "booking-1", "passenger-1", "FRONT"); !errors.Is(err, repository.ErrDocumentNotFound) {
		t.Fatalf("GetDocument() after delete error = %v", err)
	}
	if storage.Has("booking-documents/" + front + "/FRONT") {
		t.Fatal("detached object was not removed")
	}
}

func TestBookingServiceDocumentPermissionsAndIdentity(t *testing.T) {
	service, _, _, _, admin, agent := documentTestService(t, model.IDTypePassport)
	image := pngImage(t, 8, 8)
	if err := service.PutDocument(agent, "booking-1", "passenger-1", "FRONT", "image/png", image); !errors.Is(err, ErrBookingPermission) {
		t.Fatalf("agent PutDocument() error = %v", err)
	}
	if err := service.PutDocument(admin, "booking-1", "passenger-1", "FRONT", "image/png", image); err != nil {
		t.Fatalf("admin PutDocument() error = %v", err)
	}

	if err := service.PutDocument(admin, "booking-1", "missing-passenger", "FRONT", "image/png", image); !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("unknown passenger error = %v", err)
	}
	if err := service.PutDocument(admin, "other-booking", "passenger-1", "FRONT", "image/png", image); !errors.Is(err, repository.ErrBookingNotFound) {
		t.Fatalf("unknown booking error = %v", err)
	}
}

func TestBookingServiceDocumentValidation(t *testing.T) {
	validPNG := pngImage(t, 8, 8)
	tests := []struct {
		name      string
		mediaType string
		data      []byte
	}{
		{name: "malformed", mediaType: "image/png", data: []byte("not an image")},
		{name: "gif declared png", mediaType: "image/png", data: []byte("GIF89a")},
		{name: "unsupported declared", mediaType: "image/webp", data: validPNG},
		{name: "declared mismatch", mediaType: "image/jpeg", data: validPNG},
		{name: "oversized dimensions", mediaType: "image/png", data: pngImage(t, 9000, 1)},
		{name: "empty", mediaType: "image/png", data: nil},
		{name: "undersized bytes", mediaType: "image/png", data: pngBytesImage(t, 8, 8)},
		{name: "oversized bytes", mediaType: "image/png", data: make([]byte, MaxDocumentBytes+1)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := validateDocumentImage(test.mediaType, test.data); err == nil {
				t.Fatal("validateDocumentImage() accepted invalid input")
			}
		})
	}
	if mediaType, err := validateDocumentImage("image/jpeg", jpegImage(t)); err != nil || mediaType != "image/jpeg" {
		t.Fatalf("valid JPEG = %q, %v", mediaType, err)
	}
}

func TestBookingServiceDocumentFailureLeavesPreviousAttachment(t *testing.T) {
	service, _, documents, storage, admin, _ := documentTestService(t, model.IDTypePassport)
	if err := service.PutDocument(admin, "booking-1", "passenger-1", "FRONT", "image/png", pngImage(t, 8, 8)); err != nil {
		t.Fatal(err)
	}
	previous := documents.attached[documentKey("passenger-1", model.DocumentSideFront)]
	documents.finalizeErr = repository.ErrBookingRevisionStale
	if err := service.PutDocument(admin, "booking-1", "passenger-1", "FRONT", "image/png", pngImage(t, 8, 8)); !errors.Is(err, repository.ErrBookingRevisionStale) {
		t.Fatalf("replacement error = %v", err)
	}
	if documents.attached[documentKey("passenger-1", model.DocumentSideFront)] != previous {
		t.Fatal("previous attachment was lost")
	}
	if len(documents.staged) != 0 || len(documents.deleted) == 0 {
		t.Fatalf("staged upload not cleaned: staged=%d deleted=%d", len(documents.staged), len(documents.deleted))
	}
	if storage.Has("booking-documents/" + documents.deleted[0] + "/FRONT") {
		t.Fatal("failed upload object was not removed")
	}
}

func TestBookingServiceDocumentCleanupRetries(t *testing.T) {
	service, _, documents, storage, _, _ := documentTestService(t, model.IDTypePassport)
	if err := storage.Save("booking-documents/detached-doc/BACK", bytes.NewReader([]byte("old"))); err != nil {
		t.Fatal(err)
	}
	documents.candidates = []model.BookingDocument{{
		ID: "detached-doc", ObjectKey: "booking-documents/detached-doc/BACK", State: model.DocumentStateDetached,
	}}
	storage.failDeletes = 1
	if err := service.CleanupDocuments(10); err != nil {
		t.Fatalf("CleanupDocuments() error = %v", err)
	}
	if len(documents.candidates) != 1 || !storage.Has("booking-documents/detached-doc/BACK") {
		t.Fatal("failed cleanup was not retried")
	}
	if err := service.CleanupDocuments(10); err != nil {
		t.Fatalf("CleanupDocuments() retry error = %v", err)
	}
	if len(documents.candidates) != 0 || storage.Has("booking-documents/detached-doc/BACK") {
		t.Fatal("cleanup retry did not remove the object")
	}
}

func TestBookingServiceDocumentInterruptionLeavesRetryableCleanup(t *testing.T) {
	service, _, documents, storage, admin, _ := documentTestService(t, model.IDTypePassport)
	storage.failSaves = 1
	if err := service.PutDocument(admin, "booking-1", "passenger-1", "FRONT", "image/png", pngImage(t, 8, 8)); err == nil {
		t.Fatal("PutDocument() accepted a failed storage save")
	}
	if len(documents.staged) != 0 {
		t.Fatalf("failed save left staged rows: %d", len(documents.staged))
	}

	documents.finalizeErr = repository.ErrBookingRevisionStale
	storage.failDeletes = 1
	if err := service.PutDocument(admin, "booking-1", "passenger-1", "FRONT", "image/png", pngImage(t, 8, 8)); !errors.Is(err, repository.ErrBookingRevisionStale) {
		t.Fatalf("finalize failure = %v", err)
	}
	if len(documents.candidates) != 1 {
		t.Fatalf("failed discard was not queued for cleanup: %+v", documents.candidates)
	}
	if !storage.Has(documents.candidates[0].ObjectKey) {
		t.Fatal("object disappeared before cleanup")
	}
	if err := service.CleanupDocuments(10); err != nil {
		t.Fatal(err)
	}
	if len(documents.candidates) != 0 || storage.Has("booking-documents/"+documents.deleted[0]+"/FRONT") {
		t.Fatal("cleanup retry did not remove the interrupted upload")
	}
}

func TestBookingServiceDocumentRejectsStartedBooking(t *testing.T) {
	service, bookings, documents, _, admin, _ := documentTestService(t, model.IDTypePassport)
	if err := service.PutDocument(admin, "booking-1", "passenger-1", "FRONT", "image/png", pngImage(t, 8, 8)); err != nil {
		t.Fatal(err)
	}
	bookings.b.Status = model.BookingStatusStarted
	if err := service.PutDocument(admin, "booking-1", "passenger-1", "BACK", "image/png", pngImage(t, 8, 8)); !errors.Is(err, repository.ErrBookingNotEditable) {
		t.Fatalf("PutDocument() on STARTED = %v", err)
	}
	if err := service.DeleteDocument(admin, "booking-1", "passenger-1", "FRONT"); !errors.Is(err, repository.ErrBookingNotEditable) {
		t.Fatalf("DeleteDocument() on STARTED = %v", err)
	}
	if len(documents.staged) != 0 {
		t.Fatal("STARTED booking staged a document")
	}
}
