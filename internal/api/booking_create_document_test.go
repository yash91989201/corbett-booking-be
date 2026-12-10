package api_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"sync"
	"testing"

	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/repository"
	"github.com/yash91989201/corbett-booking-be/internal/service"
	"github.com/yash91989201/corbett-booking-be/internal/testutil"
)

type createDocumentResult struct {
	Booking struct {
		ID         string `json:"id"`
		Revision   int64  `json:"config_revision"`
		Passengers []struct {
			ID        string `json:"id"`
			Documents struct {
				Front bool `json:"front"`
				Back  bool `json:"back"`
			} `json:"documents"`
		} `json:"passengers"`
	} `json:"booking"`
}

type multipartFile struct {
	name      string
	mediaType string
	data      []byte
}

// multipartBody writes one booking JSON part followed by image parts.
func multipartBody(t *testing.T, config string, files []multipartFile) (string, string) {
	t.Helper()
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="booking"; filename="booking.json"`)
	header.Set("Content-Type", "application/json")
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte(config)); err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename="image-upload"`, file.name))
		header.Set("Content-Type", file.mediaType)
		part, err := writer.CreatePart(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(file.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.String(), writer.FormDataContentType()
}

func sendMultipartCreate(t *testing.T, e *apiEnvironment, cookie, body, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	return sendRawBookingRequest(t, e, rawBookingRequest{
		method: http.MethodPost, path: "/api/v1/bookings", cookie: cookie,
		csrfCookie: testCSRFToken, csrfHeader: testCSRFToken,
		contentType: contentType, body: body,
	})
}

func expectFieldError(t *testing.T, recorder *httptest.ResponseRecorder, status int, field string) {
	t.Helper()
	detail := expectError(t, recorder, status, "validation_failed")
	if detail.Fields[field] == "" {
		t.Fatalf("fields = %v, want %q, body %s", detail.Fields, field, recorder.Body.String())
	}
}

// twoPassengerBody is a valid passport roster so images are accepted.
func twoPassengerBody(agentID string) string {
	return fmt.Sprintf(`{"name":"Trip","booking_type":"indian","agent_id":%q,"scheduled_at":"2030-01-01T10:00:00Z","settings":{"ensure_opened_minutes":15},"details":{"check_in":"2030-01-02","check_out":"2030-01-03","room_count":1,"stay_id":"fixture-stay","room_id":"fixture-room"},"pax_count":{"indian":2,"foreigner":0,"senior_citizen":0,"student":0,"children":0},"passengers":[{"position":1,"name":"First Person","gender":"MALE","age":30,"pax_category":"indian","tourist_type":"INDIA_SAARC_OCI","nationality":"India","id_type":"PASSPORT","id_value":"P1111111"},{"position":2,"name":"Second Person","gender":"FEMALE","age":28,"pax_category":"indian","tourist_type":"INDIA_SAARC_OCI","nationality":"India","id_type":"PASSPORT","id_value":"P2222222"}]}`, agentID)
}

func TestBookingCreateWithPassengerDocuments(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "create-doc-admin", "create-doc-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "create-doc-agent", "create-doc-agent@example.com", model.RoleAgent, testPassword, nil)
	other := seedStaff(t, e, "create-doc-other", "create-doc-other@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	oc := e.signIn(t, other.ID)
	front := testPNG(t, 21)
	back := testPNG(t, 22)

	body, contentType := multipartBody(t, twoPassengerBody(agent.ID), []multipartFile{
		{name: "passengers[1].documents.front", mediaType: "image/png", data: front},
		{name: "passengers[2].documents.back", mediaType: "image/png", data: back},
	})
	created := sendMultipartCreate(t, e, ac, body, contentType)
	expectStatus(t, created, http.StatusCreated)
	if created.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("create response is cacheable")
	}
	result := decodeBody[createDocumentResult](t, created)
	if result.Booking.ID == "" || len(result.Booking.Passengers) != 2 {
		t.Fatalf("created booking = %+v", result.Booking)
	}
	if !result.Booking.Passengers[0].Documents.Front || result.Booking.Passengers[0].Documents.Back ||
		result.Booking.Passengers[1].Documents.Front || !result.Booking.Passengers[1].Documents.Back {
		t.Fatalf("create response documents = %+v", result.Booking.Passengers)
	}

	paths := []struct {
		path string
		data []byte
	}{
		{documentPath(result.Booking.ID, result.Booking.Passengers[0].ID, "FRONT"), front},
		{documentPath(result.Booking.ID, result.Booking.Passengers[1].ID, "BACK"), back},
	}
	for _, want := range paths {
		read := e.send(t, apiRequest{method: http.MethodGet, path: want.path, cookie: gc})
		expectStatus(t, read, http.StatusOK)
		if read.Header().Get("Cache-Control") != "no-store" || !bytes.Equal(read.Body.Bytes(), want.data) {
			t.Fatalf("read %s: headers %v, body match %t", want.path, read.Header(), bytes.Equal(read.Body.Bytes(), want.data))
		}
		expectStatus(t, e.send(t, apiRequest{method: http.MethodGet, path: want.path, cookie: oc}), http.StatusNotFound)
	}

	detail := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + result.Booking.ID, cookie: ac})
	expectStatus(t, detail, http.StatusOK)
	detailBody := decodeBody[createDocumentResult](t, detail)
	if !detailBody.Booking.Passengers[0].Documents.Front || !detailBody.Booking.Passengers[1].Documents.Back {
		t.Fatalf("detail documents = %+v", detailBody.Booking.Passengers)
	}
	var stored int
	if err := e.database.Get(&stored, `SELECT count(*) FROM booking_documents WHERE state = 'ATTACHED'`); err != nil || stored != 2 {
		t.Fatalf("attached rows = %d, error %v", stored, err)
	}
}

func TestBookingCreateMultipartWithoutImages(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "create-none-admin", "create-none-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "create-none-agent", "create-none-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	body, contentType := multipartBody(t, twoPassengerBody(agent.ID), nil)
	created := sendMultipartCreate(t, e, ac, body, contentType)
	expectStatus(t, created, http.StatusCreated)
	result := decodeBody[createDocumentResult](t, created)
	if len(result.Booking.Passengers) != 2 {
		t.Fatalf("passengers = %+v", result.Booking.Passengers)
	}
	for _, passenger := range result.Booking.Passengers {
		if passenger.Documents.Front || passenger.Documents.Back {
			t.Fatalf("documents = %+v", passenger.Documents)
		}
	}
}

func TestBookingCreateAadhaarDocumentAndMaskedIdentity(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "create-aadhaar-admin", "create-aadhaar-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "create-aadhaar-agent", "create-aadhaar-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	image := testPNG(t, 61)

	body, contentType := multipartBody(t, bookingBody(agent.ID), []multipartFile{
		{name: "passengers[1].documents.front", mediaType: "image/png", data: image},
	})
	created := sendMultipartCreate(t, e, ac, body, contentType)
	expectStatus(t, created, http.StatusCreated)
	result := decodeBody[createDocumentResult](t, created)
	if !result.Booking.Passengers[0].Documents.Front {
		t.Fatalf("documents = %+v", result.Booking.Passengers[0].Documents)
	}
	path := documentPath(result.Booking.ID, result.Booking.Passengers[0].ID, "FRONT")
	read := e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: gc})
	expectStatus(t, read, http.StatusOK)
	if !bytes.Equal(read.Body.Bytes(), image) {
		t.Fatal("Aadhaar image was not served")
	}

	identity := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + result.Booking.ID + "/passengers/" + result.Booking.Passengers[0].ID + "/identity", cookie: gc})
	expectStatus(t, identity, http.StatusOK)
	value := decodeBody[map[string]any](t, identity)
	if value["id_type"] != "AADHAAR" || value["id_value"] != "123412341234" {
		t.Fatalf("identity = %s", identity.Body.String())
	}
}

func TestBookingCreateMultipartRejections(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "create-reject-admin", "create-reject-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "create-reject-agent", "create-reject-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	passport := twoPassengerBody(agent.ID)
	image := testPNG(t, 31)

	cases := []struct {
		name       string
		fields     map[string]multipartFile
		wantStatus int
		wantField  string
	}{
		{
			name:       "unknown passenger position",
			fields:     map[string]multipartFile{"passengers[3].documents.front": {mediaType: "image/png", data: image}},
			wantStatus: http.StatusUnprocessableEntity, wantField: "passengers",
		},
		{
			name:       "duplicate side",
			fields:     map[string]multipartFile{"passengers[1].documents.front": {mediaType: "image/png", data: image}},
			wantStatus: http.StatusUnprocessableEntity, wantField: "passengers[0].documents.front",
		},
		{
			name:       "unsupported part type",
			fields:     map[string]multipartFile{"passengers[1].documents.front": {mediaType: "text/plain", data: []byte("x")}},
			wantStatus: http.StatusUnprocessableEntity, wantField: "passengers[0].documents.front",
		},
		{
			name:       "malformed image",
			fields:     map[string]multipartFile{"passengers[1].documents.front": {mediaType: "image/png", data: []byte("not an image")}},
			wantStatus: http.StatusUnprocessableEntity, wantField: "passengers[0].documents.front",
		},
		{
			name:       "undersized image",
			fields:     map[string]multipartFile{"passengers[1].documents.front": {mediaType: "image/png", data: smallPNG(t, 9)}},
			wantStatus: http.StatusUnprocessableEntity, wantField: "passengers[0].documents.front",
		},
	}
	for _, want := range cases {
		t.Run(want.name, func(t *testing.T) {
			files := make([]multipartFile, 0, len(want.fields))
			for name, file := range want.fields {
				file.name = name
				files = append(files, file)
			}
			if want.name == "duplicate side" {
				files = append(files, files[0])
			}
			body, contentType := multipartBody(t, passport, files)
			expectFieldError(t, sendMultipartCreate(t, e, ac, body, contentType), want.wantStatus, want.wantField)
		})
	}

	t.Run("unknown part", func(t *testing.T) {
		body, contentType := multipartBody(t, passport, []multipartFile{
			{name: "passengers[1].documents.side", mediaType: "image/png", data: image},
		})
		expectError(t, sendMultipartCreate(t, e, ac, body, contentType), http.StatusBadRequest, "invalid_body")
	})

	t.Run("documented config fields only", func(t *testing.T) {
		body, contentType := multipartBody(t, strings.Replace(passport, `"settings":{"ensure_opened_minutes":15}`, `"settings":{"otp":"123456"}`, 1), nil)
		expectError(t, sendMultipartCreate(t, e, ac, body, contentType), http.StatusBadRequest, "invalid_body")
	})

	t.Run("oversized image", func(t *testing.T) {
		body, contentType := multipartBody(t, passport, []multipartFile{
			{name: "passengers[1].documents.front", mediaType: "image/png", data: make([]byte, service.MaxDocumentBytes+1)},
		})
		expectError(t, sendMultipartCreate(t, e, ac, body, contentType), http.StatusRequestEntityTooLarge, "body_too_large")
	})

	t.Run("missing configuration", func(t *testing.T) {
		var buffer bytes.Buffer
		writer := multipart.NewWriter(&buffer)
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", `form-data; name="passengers[1].documents.front"; filename="image-upload"`)
		header.Set("Content-Type", "image/png")
		part, err := writer.CreatePart(header)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write(image)
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		expectError(t, sendMultipartCreate(t, e, ac, buffer.String(), writer.FormDataContentType()), http.StatusBadRequest, "invalid_body")
	})

	t.Run("duplicate configuration", func(t *testing.T) {
		var buffer bytes.Buffer
		writer := multipart.NewWriter(&buffer)
		for range 2 {
			header := make(textproto.MIMEHeader)
			header.Set("Content-Disposition", `form-data; name="booking"`)
			header.Set("Content-Type", "application/json")
			part, err := writer.CreatePart(header)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = part.Write([]byte(passport))
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		expectError(t, sendMultipartCreate(t, e, ac, buffer.String(), writer.FormDataContentType()), http.StatusBadRequest, "invalid_body")
	})

	body, contentType := multipartBody(t, passport, nil)
	missingCSRF := sendRawBookingRequest(t, e, rawBookingRequest{
		method: http.MethodPost, path: "/api/v1/bookings", cookie: ac,
		csrfCookie: testCSRFToken, contentType: contentType, body: body,
	})
	expectError(t, missingCSRF, http.StatusForbidden, "forbidden")

	var bookings int
	if err := e.database.Get(&bookings, `SELECT count(*) FROM bookings`); err != nil || bookings != 0 {
		t.Fatalf("bookings = %d, error %v", bookings, err)
	}
	if err := e.database.Get(&bookings, `SELECT count(*) FROM booking_documents`); err != nil || bookings != 0 {
		t.Fatalf("staged documents = %d, error %v", bookings, err)
	}
}

// flakyStorage fails Save or Delete while the test asks it to.
type flakyStorage struct {
	*testutil.MemoryStorage
	mu         sync.Mutex
	failSave   bool
	failDelete bool
}

func (s *flakyStorage) Save(path string, file io.Reader) error {
	s.mu.Lock()
	fail := s.failSave
	s.mu.Unlock()
	if fail {
		return errors.New("storage unavailable")
	}
	return s.MemoryStorage.Save(path, file)
}

func (s *flakyStorage) Delete(path string) error {
	s.mu.Lock()
	fail := s.failDelete
	s.mu.Unlock()
	if fail {
		return errors.New("storage unavailable")
	}
	return s.MemoryStorage.Delete(path)
}

func (s *flakyStorage) set(failSave, failDelete bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failSave, s.failDelete = failSave, failDelete
}

func TestBookingCreateDocumentsFailures(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "create-fail-admin", "create-fail-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "create-fail-agent", "create-fail-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	image := testPNG(t, 41)
	body, contentType := multipartBody(t, twoPassengerBody(agent.ID), []multipartFile{
		{name: "passengers[1].documents.front", mediaType: "image/png", data: image},
		{name: "passengers[2].documents.back", mediaType: "image/png", data: image},
	})

	storage := &flakyStorage{MemoryStorage: testutil.NewMemoryStorage(), failSave: true}
	e.bookings.UseDocuments(repository.NewBookingDocumentRepository(e.database), storage)
	expectStatus(t, sendMultipartCreate(t, e, ac, body, contentType), http.StatusInternalServerError)
	storage.set(false, false)
	assertNoBookingOrDocument(t, e)

	// A booking write that fails after staging leaves no attachment behind.
	bogus, bogusType := multipartBody(t, twoPassengerBody("missing-agent"), []multipartFile{
		{name: "passengers[1].documents.front", mediaType: "image/png", data: image},
	})
	expectFieldError(t, sendMultipartCreate(t, e, ac, bogus, bogusType), http.StatusUnprocessableEntity, "agent_id")
	assertNoBookingOrDocument(t, e)
}

func TestBookingCreateDocumentsCleanupRetriesAfterStorageFailure(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "create-cleanup-admin", "create-cleanup-admin@example.com", model.RoleAdmin, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	image := testPNG(t, 51)
	body, contentType := multipartBody(t, twoPassengerBody("missing-agent"), []multipartFile{
		{name: "passengers[1].documents.front", mediaType: "image/png", data: image},
	})

	storage := &flakyStorage{MemoryStorage: testutil.NewMemoryStorage(), failDelete: true}
	e.bookings.UseDocuments(repository.NewBookingDocumentRepository(e.database), storage)
	expectFieldError(t, sendMultipartCreate(t, e, ac, body, contentType), http.StatusUnprocessableEntity, "agent_id")

	var objectKey string
	if err := e.database.Get(&objectKey, `SELECT object_key FROM booking_documents`); err != nil {
		t.Fatalf("staged row left for cleanup: %v", err)
	}
	if !storage.Has(objectKey) {
		t.Fatal("staged object disappeared before cleanup")
	}
	storage.set(false, false)
	if err := e.bookings.CleanupDocuments(10); err != nil {
		t.Fatalf("CleanupDocuments() error = %v", err)
	}
	if storage.Has(objectKey) {
		t.Fatal("cleanup did not remove the staged object")
	}
	var rows int
	if err := e.database.Get(&rows, `SELECT count(*) FROM booking_documents`); err != nil || rows != 0 {
		t.Fatalf("document rows = %d, error %v", rows, err)
	}
}

func assertNoBookingOrDocument(t *testing.T, e *apiEnvironment) {
	t.Helper()
	for _, table := range []string{"bookings", "booking_passengers", "booking_documents"} {
		var count int
		if err := e.database.Get(&count, `SELECT count(*) FROM `+table); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if count != 0 {
			t.Fatalf("%s has %d rows after a rejected create", table, count)
		}
	}
}
