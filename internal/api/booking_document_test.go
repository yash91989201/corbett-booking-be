package api_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/service"
)

type documentDetailResult struct {
	Booking struct {
		Revision   int64 `json:"config_revision"`
		Passengers []struct {
			ID        string `json:"id"`
			Documents struct {
				Front bool `json:"front"`
				Back  bool `json:"back"`
			} `json:"documents"`
		} `json:"passengers"`
	} `json:"booking"`
}

func pngBytes(t *testing.T, fill byte) []byte {
	t.Helper()
	const side = 64
	value := image.NewRGBA(image.Rect(0, 0, side, side))
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			value.SetRGBA(x, y, color.RGBA{R: fill, G: byte(x * 4), B: byte(y * 4), A: 255})
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, value); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func smallPNG(t *testing.T, fill byte) []byte {
	return pngBytes(t, fill)
}

func testPNG(t *testing.T, fill byte) []byte {
	data := pngBytes(t, fill)
	for len(data) < service.MinDocumentBytes {
		data = append(data, 0)
	}
	return data
}

func passportBookingBody(agentID string) string {
	return strings.Replace(bookingBody(agentID), `"id_type":"AADHAAR"`, `"id_type":"PASSPORT"`, 1)
}

func documentPath(bookingID, passengerID, side string) string {
	return "/api/v1/bookings/" + bookingID + "/passengers/" + passengerID + "/documents/" + side
}

func putDocument(t *testing.T, environment *apiEnvironment, cookie, path, mediaType string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	return sendRawBookingRequest(t, environment, rawBookingRequest{
		method: http.MethodPut, path: path, cookie: cookie,
		csrfCookie: testCSRFToken, csrfHeader: testCSRFToken,
		contentType: mediaType, body: string(data),
	})
}

func TestBookingDocumentHTTP(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "doc-admin", "doc-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "doc-agent", "doc-agent@example.com", model.RoleAgent, testPassword, nil)
	other := seedStaff(t, e, "doc-other", "doc-other@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	oc := e.signIn(t, other.ID)

	created := e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: passportBookingBody(agent.ID)})
	expectStatus(t, created, http.StatusCreated)
	booking := decodeBody[createdBookingResult](t, created)
	path := documentPath(booking.Booking.ID, booking.Booking.Passengers[0].ID, "FRONT")
	front := testPNG(t, 1)

	expectStatus(t, putDocument(t, e, gc, path, "image/png", front), http.StatusForbidden)
	missingCSRF := sendRawBookingRequest(t, e, rawBookingRequest{
		method: http.MethodPut, path: path, cookie: ac, csrfCookie: testCSRFToken, contentType: "image/png", body: string(front),
	})
	expectError(t, missingCSRF, http.StatusForbidden, "forbidden")
	expectStatus(t, putDocument(t, e, ac, path, "text/plain", front), http.StatusUnsupportedMediaType)
	expectStatus(t, putDocument(t, e, ac, path, "image/png", []byte("not an image")), http.StatusUnprocessableEntity)
	expectStatus(t, putDocument(t, e, ac, "/api/v1/bookings/missing/passengers/missing/documents/FRONT", "image/png", front), http.StatusNotFound)
	expectStatus(t, putDocument(t, e, ac, documentPath(booking.Booking.ID, "missing", "FRONT"), "image/png", front), http.StatusNotFound)
	expectStatus(t, putDocument(t, e, ac, documentPath(booking.Booking.ID, booking.Booking.Passengers[0].ID, "MIDDLE"), "image/png", front), http.StatusNotFound)

	expectStatus(t, putDocument(t, e, ac, path, "image/png", front), http.StatusNoContent)
	detail := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + booking.Booking.ID, cookie: gc})
	expectStatus(t, detail, http.StatusOK)
	detailBody := decodeBody[documentDetailResult](t, detail)
	if !detailBody.Booking.Passengers[0].Documents.Front || detailBody.Booking.Passengers[0].Documents.Back {
		t.Fatalf("availability = %+v", detailBody.Booking.Passengers[0].Documents)
	}
	if strings.Contains(detail.Body.String(), "booking-documents") || strings.Contains(detail.Body.String(), "object_key") {
		t.Fatal("detail exposed a storage key")
	}

	read := e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: gc})
	expectStatus(t, read, http.StatusOK)
	if read.Header().Get("Content-Type") != "image/png" ||
		read.Header().Get("X-Content-Type-Options") != "nosniff" ||
		read.Header().Get("Cache-Control") != "no-store" ||
		!bytes.Equal(read.Body.Bytes(), front) {
		t.Fatalf("read: headers %+v, body match %t", read.Header(), bytes.Equal(read.Body.Bytes(), front))
	}
	expectStatus(t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: oc}), http.StatusNotFound)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodGet, path: path}), http.StatusUnauthorized)

	replacement := testPNG(t, 200)
	expectStatus(t, putDocument(t, e, ac, path, "image/png", replacement), http.StatusNoContent)
	read = e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: gc})
	expectStatus(t, read, http.StatusOK)
	if !bytes.Equal(read.Body.Bytes(), replacement) {
		t.Fatal("replacement was not served")
	}
	expectStatus(t, putDocument(t, e, ac, path, "image/png", testPNG(t, 3)), http.StatusNoContent)

	detail = e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + booking.Booking.ID, cookie: ac})
	expectStatus(t, detail, http.StatusOK)
	revision := decodeBody[documentDetailResult](t, detail).Booking.Revision
	reassign := e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/bookings/" + booking.Booking.ID, cookie: ac,
		body: `{"expected_revision":` + strconv.FormatInt(revision, 10) + `,"agent_id":"` + other.ID + `"}`})
	expectStatus(t, reassign, http.StatusOK)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: gc}), http.StatusNotFound)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: oc}), http.StatusOK)

	expectStatus(t, e.send(t, apiRequest{method: http.MethodDelete, path: path, cookie: gc}), http.StatusForbidden)
	if missing := sendRawBookingRequest(t, e, rawBookingRequest{method: http.MethodDelete, path: path, cookie: ac, csrfCookie: testCSRFToken}); missing.Code != http.StatusForbidden {
		t.Fatalf("delete without CSRF status = %d", missing.Code)
	}
	expectStatus(t, e.send(t, apiRequest{method: http.MethodDelete, path: path, cookie: ac}), http.StatusNoContent)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: oc}), http.StatusNotFound)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodDelete, path: path, cookie: ac}), http.StatusNotFound)
	detail = e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + booking.Booking.ID, cookie: ac})
	expectStatus(t, detail, http.StatusOK)
	if decodeBody[documentDetailResult](t, detail).Booking.Passengers[0].Documents.Front {
		t.Fatal("deleted document still advertised")
	}
}

func TestBookingDocumentHTTPAadhaarAndOversizedImages(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "doc-aadhaar-admin", "doc-aadhaar-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "doc-aadhaar-agent", "doc-aadhaar-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	booking := createBooking(t, e, ac, agent.ID)
	path := documentPath(booking.Booking.ID, booking.Booking.Passengers[0].ID, "BACK")

	image := testPNG(t, 7)
	expectStatus(t, putDocument(t, e, ac, path, "image/png", image), http.StatusNoContent)
	read := e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: ac})
	expectStatus(t, read, http.StatusOK)
	if !bytes.Equal(read.Body.Bytes(), image) {
		t.Fatal("Aadhaar image was not served")
	}

	undersized := smallPNG(t, 3)
	expectStatus(t, putDocument(t, e, ac, path, "image/png", undersized), http.StatusUnprocessableEntity)

	oversized := make([]byte, service.MaxDocumentBytes+1)
	expectError(t, putDocument(t, e, ac, path, "image/png", oversized), http.StatusRequestEntityTooLarge, "body_too_large")
}

func TestBookingDocumentHTTPKeepsPreviousImageWhenReplacementIsRejected(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "doc-keep-admin", "doc-keep-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "doc-keep-agent", "doc-keep-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	created := e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: passportBookingBody(agent.ID)})
	expectStatus(t, created, http.StatusCreated)
	booking := decodeBody[createdBookingResult](t, created)
	path := documentPath(booking.Booking.ID, booking.Booking.Passengers[0].ID, "FRONT")
	original := testPNG(t, 9)
	expectStatus(t, putDocument(t, e, ac, path, "image/png", original), http.StatusNoContent)
	expectStatus(t, putDocument(t, e, ac, path, "image/png", []byte("broken")), http.StatusUnprocessableEntity)
	read := e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: ac})
	expectStatus(t, read, http.StatusOK)
	if !bytes.Equal(read.Body.Bytes(), original) {
		t.Fatal("failed replacement removed the previous image")
	}
}

func TestBookingDocumentHTTPKeepsImagesWhenIdentityValueIsResent(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "doc-identity-admin", "doc-identity-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "doc-identity-agent", "doc-identity-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	created := e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: passportBookingBody(agent.ID)})
	expectStatus(t, created, http.StatusCreated)
	booking := decodeBody[createdBookingResult](t, created)
	bookingPath := "/api/v1/bookings/" + booking.Booking.ID
	documentPath := documentPath(booking.Booking.ID, booking.Booking.Passengers[0].ID, "FRONT")
	expectStatus(t, putDocument(t, e, ac, documentPath, "image/png", testPNG(t, 11)), http.StatusNoContent)

	detail := e.send(t, apiRequest{method: http.MethodGet, path: bookingPath, cookie: ac})
	expectStatus(t, detail, http.StatusOK)
	revision := decodeBody[documentDetailResult](t, detail).Booking.Revision
	roster := fmt.Sprintf(`{"expected_revision":%d,"pax_count":{"indian":1,"foreigner":0,"senior_citizen":0,"student":0,"children":0},"passengers":[{"id":%q,"position":1,"name":"Test Person","gender":"MALE","age":30,"pax_category":"indian","tourist_type":"INDIA_SAARC_OCI","nationality":"India","id_type":"PASSPORT","id_value":"123412341234"}]}`, revision, booking.Booking.Passengers[0].ID)
	updated := e.send(t, apiRequest{method: http.MethodPatch, path: bookingPath, cookie: ac, body: roster})
	expectStatus(t, updated, http.StatusOK)
	detail = e.send(t, apiRequest{method: http.MethodGet, path: bookingPath, cookie: ac})
	expectStatus(t, detail, http.StatusOK)
	if !decodeBody[documentDetailResult](t, detail).Booking.Passengers[0].Documents.Front {
		t.Fatal("resending the same identity value detached the image")
	}
}
