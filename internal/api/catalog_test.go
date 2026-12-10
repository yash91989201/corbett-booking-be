package api_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/yash91989201/corbett-booking-be/internal/model"
)

func bookingBodyFor(agentID, stayID, roomID string) string {
	return fmt.Sprintf(`{"name":"Trip","booking_type":"indian","agent_id":%q,"scheduled_at":"2030-01-01T10:00:00Z","settings":{"ensure_opened_minutes":15},"details":{"check_in":"2030-01-02","check_out":"2030-01-03","room_count":1,"stay_id":%q,"room_id":%q},"pax_count":{"indian":1,"foreigner":0,"senior_citizen":0,"student":0,"children":0},"passengers":[{"position":1,"name":"Test Person","gender":"MALE","age":30,"pax_category":"indian","tourist_type":"INDIA_SAARC_OCI","nationality":"India","id_type":"AADHAAR","id_value":"123412341234"}]}`, agentID, stayID, roomID)
}

func createStay(t *testing.T, e *apiEnvironment, cookie, name string) model.Stay {
	t.Helper()
	recorder := e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/stays", cookie: cookie, body: `{"name":` + fmt.Sprintf("%q", name) + `}`})
	expectStatus(t, recorder, http.StatusCreated)
	return decodeBody[struct {
		Stay model.Stay `json:"stay"`
	}](t, recorder).Stay
}

func createRoom(t *testing.T, e *apiEnvironment, cookie, stayID, name string) model.Room {
	t.Helper()
	recorder := e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/stays/" + stayID + "/rooms", cookie: cookie, body: `{"name":` + fmt.Sprintf("%q", name) + `}`})
	expectStatus(t, recorder, http.StatusCreated)
	return decodeBody[struct {
		Room model.Room `json:"room"`
	}](t, recorder).Room
}

func TestBookingCatalogAdminFlow(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "catalog-admin", "catalog-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "catalog-agent", "catalog-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)

	// Agents cannot read or change the catalog.
	expectError(t, e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/stays", cookie: gc}), http.StatusForbidden, "forbidden")
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/stays", cookie: gc, body: `{"name":"Denied"}`}), http.StatusForbidden, "forbidden")

	// Writes need the CSRF header even with a valid cookie.
	missing := rawBookingRequest{method: http.MethodPost, path: "/api/v1/stays", cookie: ac, csrfCookie: testCSRFToken, body: `{"name":"No CSRF"}`}
	expectError(t, sendRawBookingRequest(t, e, missing), http.StatusForbidden, "forbidden")

	stay := createStay(t, e, ac, "  Dhikala FRH  ")
	if stay.Name != "Dhikala FRH" || len(stay.Rooms) != 0 {
		t.Fatalf("created stay = %+v", stay)
	}
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/stays", cookie: ac, body: `{"name":"dhikala frh"}`}), http.StatusConflict, "duplicate_stay_name")

	room := createRoom(t, e, ac, stay.ID, "FRH Room")
	if room.StayID != stay.ID || room.Name != "FRH Room" {
		t.Fatalf("created room = %+v", room)
	}
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/stays/" + stay.ID + "/rooms", cookie: ac, body: `{"name":"frh room"}`}), http.StatusConflict, "duplicate_room_name")

	// List returns the room under its stay.
	list := decodeBody[struct {
		Items []model.Stay `json:"items"`
	}](t, e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/stays", cookie: ac}))
	found := false
	for _, listed := range list.Items {
		if listed.ID == stay.ID && len(listed.Rooms) == 1 && listed.Rooms[0].ID == room.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("catalog list = %+v", list.Items)
	}

	// Archiving a room makes it unavailable for a new booking.
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/stays/" + stay.ID + "/rooms/" + room.ID + "/archive", cookie: ac}), http.StatusNoContent)
	body := bookingBodyFor(agent.ID, stay.ID, room.ID)
	detail := expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: body}), http.StatusUnprocessableEntity, "validation_failed")
	if detail.Fields["room_id"] == "" {
		t.Fatalf("archived room fields = %v", detail.Fields)
	}

	// A room under the wrong stay is a field error too.
	other := createStay(t, e, ac, "Gairal")
	detail = expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: bookingBodyFor(agent.ID, other.ID, room.ID)}), http.StatusUnprocessableEntity, "validation_failed")
	if detail.Fields["room_id"] == "" {
		t.Fatalf("mismatched stay fields = %v", detail.Fields)
	}

	// A room cannot be added to an archived stay, and its active rooms become
	// unavailable through the parent.
	active := createRoom(t, e, ac, other.ID, "Machan")
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/stays/" + other.ID + "/archive", cookie: ac}), http.StatusNoContent)
	expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/stays/" + other.ID + "/rooms", cookie: ac, body: `{"name":"Late"}`}), http.StatusUnprocessableEntity, "validation_failed")
	detail = expectError(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: bookingBodyFor(agent.ID, other.ID, active.ID)}), http.StatusUnprocessableEntity, "validation_failed")
	if detail.Fields["stay_id"] == "" {
		t.Fatalf("archived stay fields = %v", detail.Fields)
	}
}

type selectionDetail struct {
	Booking struct {
		ID             string `json:"id"`
		ConfigRevision int64  `json:"config_revision"`
		Details        struct {
			RoomID       string `json:"room_id"`
			StayID       string `json:"stay_id"`
			StayName     string `json:"stay_name"`
			RoomName     string `json:"room_name"`
			RoomArchived bool   `json:"room_archived"`
		} `json:"details"`
	} `json:"booking"`
}

func TestBookingCatalogSelectionEdits(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "selection-admin", "selection-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "selection-agent", "selection-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)

	stay := createStay(t, e, ac, "Dhikala FRH")
	first := createRoom(t, e, ac, stay.ID, "FRH Room")
	second := createRoom(t, e, ac, stay.ID, "Forest Room")

	created := e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: bookingBodyFor(agent.ID, stay.ID, first.ID)})
	expectStatus(t, created, http.StatusCreated)
	id := decodeBody[selectionDetail](t, created).Booking.ID

	// A changed selection is revisioned and recorded in history.
	changed := e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/bookings/" + id, cookie: ac, body: fmt.Sprintf(
		`{"expected_revision":1,"details":{"check_in":"2030-01-02","check_out":"2030-01-03","room_count":1,"stay_id":%q,"room_id":%q}}`, stay.ID, second.ID)})
	expectStatus(t, changed, http.StatusOK)
	detail := decodeBody[selectionDetail](t, changed).Booking
	if detail.Details.RoomID != second.ID || detail.Details.StayID != stay.ID || detail.Details.RoomName != "Forest Room" {
		t.Fatalf("changed selection = %+v", detail.Details)
	}
	changes := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + id + "/changes", cookie: ac})
	expectStatus(t, changes, http.StatusOK)
	if !strings.Contains(changes.Body.String(), "details.room_id") {
		t.Fatalf("history does not record the selection change: %s", changes.Body.String())
	}

	// Archiving the selected room keeps the label and allows unrelated edits.
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/stays/" + stay.ID + "/rooms/" + second.ID + "/archive", cookie: ac}), http.StatusNoContent)
	renamed := e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/bookings/" + id, cookie: ac, body: `{"expected_revision":2,"name":"Renamed"}`})
	expectStatus(t, renamed, http.StatusOK)
	// An unchanged selection also saves with its details supplied.
	saved := e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/bookings/" + id, cookie: ac, body: fmt.Sprintf(
		`{"expected_revision":3,"details":{"check_in":"2030-01-02","check_out":"2030-01-04","room_count":2,"stay_id":%q,"room_id":%q}}`, stay.ID, second.ID)})
	expectStatus(t, saved, http.StatusOK)
	detail = decodeBody[selectionDetail](t, saved).Booking
	if detail.Details.RoomName != "Forest Room" || !detail.Details.RoomArchived {
		t.Fatalf("archived selection after save = %+v", detail.Details)
	}

	// Selecting another archived room is rejected and leaves the booking.
	third := createRoom(t, e, ac, stay.ID, "Machan")
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/stays/" + stay.ID + "/rooms/" + third.ID + "/archive", cookie: ac}), http.StatusNoContent)
	rejected := e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/bookings/" + id, cookie: ac, body: fmt.Sprintf(
		`{"expected_revision":4,"details":{"check_in":"2030-01-02","check_out":"2030-01-03","room_count":1,"stay_id":%q,"room_id":%q}}`, stay.ID, third.ID)})
	detailError := expectError(t, rejected, http.StatusUnprocessableEntity, "validation_failed")
	if detailError.Fields["room_id"] == "" {
		t.Fatalf("archived selection fields = %v", detailError.Fields)
	}
}

func TestBookingCatalogRename(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "rename-admin", "rename-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "rename-agent", "rename-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)

	stay := createStay(t, e, ac, "Dhikala FRH")
	room := createRoom(t, e, ac, stay.ID, "FRH Room")
	otherRoom := createRoom(t, e, ac, stay.ID, "Forest Room")
	otherStay := createStay(t, e, ac, "Gairal")

	created := e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: bookingBodyFor(agent.ID, stay.ID, room.ID)})
	expectStatus(t, created, http.StatusCreated)
	bookingID := decodeBody[selectionDetail](t, created).Booking.ID

	// Agents cannot rename; the API denies without changing the catalog.
	expectError(t, e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/stays/" + stay.ID, cookie: gc, body: `{"name":"Agent Rename"}`}), http.StatusForbidden, "forbidden")

	// Renaming a room keeps its identity and updates booking labels.
	renamedRoom := e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/stays/" + stay.ID + "/rooms/" + room.ID, cookie: ac, body: `{"name":"  FRH Dormitory  "}`})
	expectStatus(t, renamedRoom, http.StatusOK)
	renamed := decodeBody[struct {
		Room model.Room `json:"room"`
	}](t, renamedRoom).Room
	if renamed.ID != room.ID || renamed.Name != "FRH Dormitory" || renamed.StayID != stay.ID {
		t.Fatalf("renamed room = %+v", renamed)
	}
	detail := decodeBody[selectionDetail](t, e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + bookingID, cookie: ac})).Booking
	if detail.Details.RoomName != "FRH Dormitory" || detail.Details.RoomID != room.ID {
		t.Fatalf("booking after room rename = %+v", detail.Details)
	}

	// Renaming a stay updates its booking label and keeps room membership.
	renamedStay := e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/stays/" + stay.ID, cookie: ac, body: `{"name":"Dhikala Forest Rest House"}`})
	expectStatus(t, renamedStay, http.StatusOK)
	detail = decodeBody[selectionDetail](t, e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + bookingID, cookie: ac})).Booking
	if detail.Details.StayID != stay.ID || detail.Details.StayName != "Dhikala Forest Rest House" {
		t.Fatalf("booking after stay rename = %+v", detail.Details)
	}

	// Duplicates keep the old names: stay names are global, room names are
	// per stay.
	expectError(t, e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/stays/" + stay.ID, cookie: ac, body: `{"name":"GAIRAL"}`}), http.StatusConflict, "duplicate_stay_name")
	expectError(t, e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/stays/" + stay.ID + "/rooms/" + room.ID, cookie: ac, body: `{"name":"forest room"}`}), http.StatusConflict, "duplicate_room_name")
	list := decodeBody[struct {
		Items []model.Stay `json:"items"`
	}](t, e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/stays", cookie: ac}))
	for _, item := range list.Items {
		if item.ID == stay.ID && item.Name != "Dhikala Forest Rest House" {
			t.Fatalf("stay name after conflict = %q", item.Name)
		}
		if item.ID == otherStay.ID && item.Name != "Gairal" {
			t.Fatalf("other stay name after conflict = %q", item.Name)
		}
	}

	// Archived entries can still be renamed for readable history; they stay
	// archived and unavailable.
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/stays/" + stay.ID + "/rooms/" + otherRoom.ID + "/archive", cookie: ac}), http.StatusNoContent)
	archivedRename := e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/stays/" + stay.ID + "/rooms/" + otherRoom.ID, cookie: ac, body: `{"name":"Forest Annexe"}`})
	expectStatus(t, archivedRename, http.StatusOK)
	archived := decodeBody[struct {
		Room model.Room `json:"room"`
	}](t, archivedRename).Room
	if archived.ArchivedAt == nil || archived.Name != "Forest Annexe" {
		t.Fatalf("archived rename = %+v", archived)
	}
}
