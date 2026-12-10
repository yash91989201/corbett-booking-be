package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/model"
)

type changeTestField struct {
	Field       string  `json:"field"`
	Operation   string  `json:"operation"`
	PassengerID string  `json:"passenger_id"`
	OldName     *string `json:"old_name"`
	NewName     *string `json:"new_name"`
}

type changeTestEvent struct {
	ID         int64             `json:"id"`
	ActorID    string            `json:"actor_id"`
	ActorRole  string            `json:"actor_role"`
	OccurredAt time.Time         `json:"occurred_at"`
	Changes    []changeTestField `json:"changes"`
}

type changeTestPage struct {
	Items      []changeTestEvent `json:"items"`
	NextCursor *string           `json:"next_cursor"`
}

type changeTestPassenger struct {
	ID          string `json:"id"`
	Position    int    `json:"position"`
	Name        string `json:"name"`
	Gender      string `json:"gender"`
	Age         int    `json:"age"`
	PaxCategory string `json:"pax_category"`
	TouristType string `json:"tourist_type"`
	Nationality string `json:"nationality"`
	IDType      string `json:"id_type"`
}

type changeTestDetail struct {
	Booking struct {
		Name     string `json:"name"`
		Status   string `json:"status"`
		Revision int64  `json:"config_revision"`
		PaxCount struct {
			Indian        int `json:"indian"`
			Foreigner     int `json:"foreigner"`
			SeniorCitizen int `json:"senior_citizen"`
			Student       int `json:"student"`
			Children      int `json:"children"`
		} `json:"pax_count"`
		Passengers []changeTestPassenger `json:"passengers"`
		Settings   struct {
			OTPPath string `json:"otp_path"`
		} `json:"settings"`
	} `json:"booking"`
}

func getChangeHistory(t *testing.T, e *apiEnvironment, cookie, bookingID, query string) *httptest.ResponseRecorder {
	t.Helper()
	path := "/api/v1/bookings/" + bookingID + "/changes" + query
	return e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: cookie})
}

func decodeChangePage(t *testing.T, recorder *httptest.ResponseRecorder) changeTestPage {
	t.Helper()
	expectStatus(t, recorder, http.StatusOK)
	if recorder.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("change history response is cacheable")
	}
	return decodeBody[changeTestPage](t, recorder)
}

func getChangeDetail(t *testing.T, e *apiEnvironment, cookie, bookingID string) changeTestDetail {
	t.Helper()
	detail := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + bookingID, cookie: cookie})
	expectStatus(t, detail, http.StatusOK)
	return decodeBody[changeTestDetail](t, detail)
}

func changeNamePatch(t *testing.T, revision int64, name string) string {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"expected_revision": revision, "name": name})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// changeRosterPatch rebuilds the full passengers array from a detail response,
// so the request mirrors what a client resends. Detail redacts id_value, so
// the caller supplies the value to send.
func changeRosterPatch(t *testing.T, detail changeTestDetail, idValue string, mutate func(passenger map[string]any)) string {
	t.Helper()
	if len(detail.Booking.Passengers) != 1 {
		t.Fatalf("passengers = %d, want 1", len(detail.Booking.Passengers))
	}
	p := detail.Booking.Passengers[0]
	passenger := map[string]any{
		"id": p.ID, "position": p.Position, "name": p.Name, "gender": p.Gender,
		"age": p.Age, "pax_category": p.PaxCategory, "tourist_type": p.TouristType,
		"nationality": p.Nationality, "id_type": p.IDType, "id_value": idValue,
	}
	if mutate != nil {
		mutate(passenger)
	}
	raw, err := json.Marshal(map[string]any{
		"expected_revision": detail.Booking.Revision,
		"pax_count":         detail.Booking.PaxCount,
		"passengers":        []map[string]any{passenger},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func storedChangeJSON(t *testing.T, e *apiEnvironment) string {
	t.Helper()
	var out string
	if err := e.database.QueryRow(`SELECT COALESCE(string_agg(changes::text, ''), '') FROM booking_change_events`).Scan(&out); err != nil {
		t.Fatalf("read stored changes: %v", err)
	}
	return out
}

func changeEntriesForField(page changeTestPage, field string) []changeTestField {
	var out []changeTestField
	for _, event := range page.Items {
		for _, change := range event.Changes {
			if change.Field == field {
				out = append(out, change)
			}
		}
	}
	return out
}

func seedChangePair(t *testing.T, e *apiEnvironment, prefix string) (admin *model.User, agent *model.User) {
	t.Helper()
	admin = seedStaff(t, e, prefix+"-admin", prefix+"-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent = seedStaff(t, e, prefix+"-agent", prefix+"-agent@example.com", model.RoleAgent, testPassword, nil)
	return admin, agent
}

func TestBookingChangeHTTP(t *testing.T) {
	t.Run("rename records decrypted name change", func(t *testing.T) {
		e := newAPIEnvironment(t)
		admin, agent := seedChangePair(t, e, "change-rename")
		ac := e.signIn(t, admin.ID)
		gc := e.signIn(t, agent.ID)
		booking := createBooking(t, e, ac, agent.ID)
		path := "/api/v1/bookings/" + booking.Booking.ID
		passengerID := booking.Booking.Passengers[0].ID

		detail := getChangeDetail(t, e, ac, booking.Booking.ID)
		before := time.Now()
		renamed := e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac,
			body: changeRosterPatch(t, detail, "123412341234", func(p map[string]any) { p["name"] = "Renamed Person" })})
		expectStatus(t, renamed, http.StatusOK)

		page := decodeChangePage(t, getChangeHistory(t, e, ac, booking.Booking.ID, ""))
		if len(page.Items) != 1 {
			t.Fatalf("events = %d, want 1", len(page.Items))
		}
		event := page.Items[0]
		if event.ActorID != admin.ID || event.ActorRole != "admin" {
			t.Fatalf("actor = %s/%s, want %s/admin", event.ActorID, event.ActorRole, admin.ID)
		}
		if event.OccurredAt.IsZero() || event.OccurredAt.Before(before.Add(-5*time.Minute)) || event.OccurredAt.After(time.Now().Add(5*time.Minute)) {
			t.Fatalf("occurred_at = %v, want near test time", event.OccurredAt)
		}
		if len(event.Changes) != 1 {
			t.Fatalf("changes = %+v, want one name edit", event.Changes)
		}
		change := event.Changes[0]
		if change.Field != "passengers."+passengerID+".name" || change.Operation != "update" || change.PassengerID != passengerID {
			t.Fatalf("change = %+v", change)
		}
		if change.OldName == nil || *change.OldName != "Test Person" || change.NewName == nil || *change.NewName != "Renamed Person" {
			t.Fatalf("names = %+v, want Test Person -> Renamed Person", change)
		}
		if page.NextCursor != nil {
			t.Fatalf("next_cursor = %q, want null", *page.NextCursor)
		}

		expectError(t, getChangeHistory(t, e, gc, booking.Booking.ID, ""), http.StatusForbidden, "forbidden")
	})

	t.Run("failed and no-op writes leave no events", func(t *testing.T) {
		e := newAPIEnvironment(t)
		admin, agent := seedChangePair(t, e, "change-quiet")
		ac := e.signIn(t, admin.ID)
		booking := createBooking(t, e, ac, agent.ID)
		path := "/api/v1/bookings/" + booking.Booking.ID

		empty := decodeChangePage(t, getChangeHistory(t, e, ac, booking.Booking.ID, ""))
		if len(empty.Items) != 0 || empty.NextCursor != nil {
			t.Fatalf("fresh history = %+v, want empty", empty)
		}

		for _, tc := range []struct {
			name   string
			body   string
			status int
			code   string
		}{
			{name: "invalid name", body: `{"expected_revision":1,"name":""}`, status: http.StatusUnprocessableEntity, code: "validation_failed"},
			{name: "stale revision", body: `{"expected_revision":2,"name":"Stale"}`, status: http.StatusConflict, code: "stale_revision"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				recorder := e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac, body: tc.body})
				expectError(t, recorder, tc.status, tc.code)
			})
		}

		detail := getChangeDetail(t, e, ac, booking.Booking.ID)
		noop := e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac,
			body: changeRosterPatch(t, detail, "123412341234", nil)})
		expectStatus(t, noop, http.StatusOK)

		after := getChangeDetail(t, e, ac, booking.Booking.ID)
		if after.Booking.Status != string(model.BookingStatusCreated) {
			t.Fatalf("status = %q, want CREATED", after.Booking.Status)
		}
		still := decodeChangePage(t, getChangeHistory(t, e, ac, booking.Booking.ID, ""))
		if len(still.Items) != 0 || still.NextCursor != nil {
			t.Fatalf("history after failed and no-op writes = %+v, want empty", still)
		}
	})

	t.Run("sensitive values stay redacted", func(t *testing.T) {
		e := newAPIEnvironment(t)
		admin, agent := seedChangePair(t, e, "change-redact")
		ac := e.signIn(t, admin.ID)
		gc := e.signIn(t, agent.ID)
		booking := createBooking(t, e, ac, agent.ID)
		path := "/api/v1/bookings/" + booking.Booking.ID
		passengerID := booking.Booking.Passengers[0].ID

		detail := getChangeDetail(t, e, ac, booking.Booking.ID)
		renamed := e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac,
			body: changeRosterPatch(t, detail, "123412341234", func(p map[string]any) { p["name"] = "Redacted Name" })})
		expectStatus(t, renamed, http.StatusOK)

		var nameRow string
		if err := e.database.QueryRow(`SELECT changes::text FROM booking_change_events ORDER BY id DESC LIMIT 1`).Scan(&nameRow); err != nil {
			t.Fatalf("read name event: %v", err)
		}
		for _, want := range []string{"old_name_encrypted", "new_name_encrypted", "name_key_id"} {
			if !strings.Contains(nameRow, want) {
				t.Fatalf("stored name event lacks %q: %s", want, nameRow)
			}
		}
		for _, leaked := range []string{"Test Person", "Redacted Name"} {
			if strings.Contains(nameRow, leaked) {
				t.Fatalf("stored name event leaked %q: %s", leaked, nameRow)
			}
		}

		settingsRaw, err := json.Marshal(map[string]any{
			"expected_revision": getChangeDetail(t, e, ac, booking.Booking.ID).Booking.Revision,
			"settings":          map[string]any{"whatsapp_number": "+18000000001", "otp_path": "reuse"},
		})
		if err != nil {
			t.Fatal(err)
		}
		expectStatus(t, e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac, body: string(settingsRaw)}), http.StatusOK)
		if got := getChangeDetail(t, e, ac, booking.Booking.ID).Booking.Settings.OTPPath; got != "reuse" {
			t.Fatalf("saved otp_path = %q, want reuse", got)
		}

		identity := e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac,
			body: changeRosterPatch(t, getChangeDetail(t, e, ac, booking.Booking.ID), "567856785678", nil)})
		expectStatus(t, identity, http.StatusOK)

		expectStatus(t, e.send(t, apiRequest{method: http.MethodPut, path: path + "/feedback", cookie: gc, body: `{"agent_feedback":"secret feedback"}`}), http.StatusNoContent)

		history := getChangeHistory(t, e, ac, booking.Booking.ID, "")
		page := decodeChangePage(t, history)
		for _, leaked := range []string{`"5678"`, "secret feedback", "+18000000001", "18000000001"} {
			if strings.Contains(history.Body.String(), leaked) {
				t.Fatalf("history API leaked %q: %s", leaked, history.Body.String())
			}
		}
		if got := changeEntriesForField(page, "settings.whatsapp_number"); len(got) != 1 || got[0].Operation != "update" {
			t.Fatalf("settings entries = %+v, want one update", got)
		}
		if got := changeEntriesForField(page, "settings.otp_path"); len(got) != 1 || got[0].Operation != "update" {
			t.Fatalf("otp_path entries = %+v, want one update", got)
		}
		if strings.Contains(history.Body.String(), `"reuse"`) {
			t.Fatalf("history leaked the OTP path value: %s", history.Body.String())
		}
		idEntries := changeEntriesForField(page, "passengers."+passengerID+".id_value")
		if len(idEntries) == 0 {
			idEntries = changeEntriesForField(page, "passengers."+passengerID+".id_type")
		}
		if len(idEntries) != 1 || idEntries[0].Operation != "update" {
			t.Fatalf("identity entries = %+v, want one update", idEntries)
		}
		if got := changeEntriesForField(page, "agent_feedback"); len(got) != 1 || got[0].Operation != "update" {
			t.Fatalf("feedback entries = %+v, want one update", got)
		}

		stored := storedChangeJSON(t, e)
		for _, leaked := range []string{`"5678"`, "secret feedback", "+18000000001", "18000000001"} {
			if strings.Contains(stored, leaked) {
				t.Fatalf("stored events leaked %q: %s", leaked, stored)
			}
		}
	})

	t.Run("documents record create and delete", func(t *testing.T) {
		e := newAPIEnvironment(t)
		admin, agent := seedChangePair(t, e, "change-doc")
		ac := e.signIn(t, admin.ID)
		created := e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: passportBookingBody(agent.ID)})
		expectStatus(t, created, http.StatusCreated)
		booking := decodeBody[createdBookingResult](t, created)
		passengerID := booking.Booking.Passengers[0].ID
		docPath := documentPath(booking.Booking.ID, passengerID, "FRONT")

		expectStatus(t, putDocument(t, e, ac, docPath, "image/png", testPNG(t, 5)), http.StatusNoContent)
		expectStatus(t, e.send(t, apiRequest{method: http.MethodDelete, path: docPath, cookie: ac}), http.StatusNoContent)

		history := getChangeHistory(t, e, ac, booking.Booking.ID, "")
		page := decodeChangePage(t, history)
		if len(page.Items) != 2 {
			t.Fatalf("events = %d, want 2", len(page.Items))
		}
		field := "passengers." + passengerID + ".documents.FRONT"
		if len(page.Items[0].Changes) != 1 || page.Items[0].Changes[0].Field != field || page.Items[0].Changes[0].Operation != "delete" {
			t.Fatalf("newest = %+v, want delete of %s", page.Items[0].Changes, field)
		}
		older := page.Items[1].Changes
		if len(older) != 1 || older[0].Field != field || (older[0].Operation != "create" && older[0].Operation != "update") {
			t.Fatalf("older = %+v, want create/update of %s", older, field)
		}
		for _, leaked := range []string{"object_key", "media_type", "booking-documents", "presigned", "image/png", `"size"`, `"url"`} {
			if strings.Contains(history.Body.String(), leaked) {
				t.Fatalf("history API leaked %q: %s", leaked, history.Body.String())
			}
		}
	})

	t.Run("auth and pagination", func(t *testing.T) {
		e := newAPIEnvironment(t)
		admin, agent := seedChangePair(t, e, "change-page")
		ac := e.signIn(t, admin.ID)
		booking := createBooking(t, e, ac, agent.ID)
		path := "/api/v1/bookings/" + booking.Booking.ID

		expectError(t, getChangeHistory(t, e, ac, "missing-booking", ""), http.StatusNotFound, "not_found")
		for _, query := range []string{"?limit=0", "?limit=101", "?cursor=not-a-cursor"} {
			recorder := getChangeHistory(t, e, ac, booking.Booking.ID, query)
			expectError(t, recorder, http.StatusUnprocessableEntity, "validation_failed")
		}

		expectStatus(t, e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac, body: changeNamePatch(t, 1, "First Edit")}), http.StatusOK)
		expectStatus(t, e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: ac, body: changeNamePatch(t, 2, "Second Edit")}), http.StatusOK)

		first := decodeChangePage(t, getChangeHistory(t, e, ac, booking.Booking.ID, "?limit=1"))
		if len(first.Items) != 1 || first.NextCursor == nil || *first.NextCursor == "" {
			t.Fatalf("first page = %+v, want one item plus cursor", first)
		}
		second := decodeChangePage(t, getChangeHistory(t, e, ac, booking.Booking.ID, "?limit=1&cursor="+url.QueryEscape(*first.NextCursor)))
		if len(second.Items) != 1 || second.NextCursor != nil {
			t.Fatalf("second page = %+v, want one item and null cursor", second)
		}
		if second.Items[0].ID >= first.Items[0].ID {
			t.Fatalf("page order = %d then %d, want newest first", first.Items[0].ID, second.Items[0].ID)
		}

		all := decodeChangePage(t, getChangeHistory(t, e, ac, booking.Booking.ID, ""))
		if len(all.Items) != 2 || all.Items[0].ID != first.Items[0].ID || all.Items[1].ID != second.Items[0].ID {
			t.Fatalf("full list = %+v, want newest first", all.Items)
		}
	})

	t.Run("actor survives account deletion", func(t *testing.T) {
		e := newAPIEnvironment(t)
		gone := seedStaff(t, e, "change-gone-admin", "change-gone-admin@example.com", model.RoleAdmin, testPassword, nil)
		keeper := seedStaff(t, e, "change-keep-admin", "change-keep-admin@example.com", model.RoleAdmin, testPassword, nil)
		agent := seedStaff(t, e, "change-gone-agent", "change-gone-agent@example.com", model.RoleAgent, testPassword, nil)
		gc := e.signIn(t, gone.ID)
		kc := e.signIn(t, keeper.ID)
		booking := createBooking(t, e, gc, agent.ID)
		path := "/api/v1/bookings/" + booking.Booking.ID
		expectStatus(t, e.send(t, apiRequest{method: http.MethodPatch, path: path, cookie: gc, body: changeNamePatch(t, 1, "Before Deletion")}), http.StatusOK)

		if _, err := e.database.Exec(`DELETE FROM users WHERE id = $1`, gone.ID); err != nil {
			t.Fatalf("delete admin: %v", err)
		}

		page := decodeChangePage(t, getChangeHistory(t, e, kc, booking.Booking.ID, ""))
		if len(page.Items) != 1 || page.Items[0].ActorID != gone.ID || page.Items[0].ActorRole != "admin" {
			t.Fatalf("events = %+v, want one edit by %s/admin", page.Items, gone.ID)
		}
	})

	t.Run("feedback no-op and failed document leave no event", func(t *testing.T) {
		e := newAPIEnvironment(t)
		admin, agent := seedChangePair(t, e, "change-quiet-doc")
		ac := e.signIn(t, admin.ID)
		gc := e.signIn(t, agent.ID)
		created := e.send(t, apiRequest{method: http.MethodPost, path: "/api/v1/bookings", cookie: ac, body: passportBookingBody(agent.ID)})
		expectStatus(t, created, http.StatusCreated)
		booking := decodeBody[createdBookingResult](t, created)
		path := "/api/v1/bookings/" + booking.Booking.ID
		docPath := documentPath(booking.Booking.ID, booking.Booking.Passengers[0].ID, "FRONT")

		expectStatus(t, e.send(t, apiRequest{method: http.MethodPut, path: path + "/feedback", cookie: gc, body: `{"agent_feedback":"same note"}`}), http.StatusNoContent)
		expectStatus(t, e.send(t, apiRequest{method: http.MethodPut, path: path + "/feedback", cookie: gc, body: `{"agent_feedback":"same note"}`}), http.StatusNoContent)
		expectStatus(t, putDocument(t, e, ac, docPath, "text/plain", []byte("not an image")), http.StatusUnsupportedMediaType)

		page := decodeChangePage(t, getChangeHistory(t, e, ac, booking.Booking.ID, ""))
		if len(page.Items) != 1 || len(page.Items[0].Changes) != 1 || page.Items[0].Changes[0].Field != "agent_feedback" {
			t.Fatalf("events = %+v, want one feedback event", page.Items)
		}
	})
}
