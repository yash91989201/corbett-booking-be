package api_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yash91989201/corbett-booking-be/internal/model"
)

type runLogTestPage struct {
	Items []struct {
		ID         int64  `json:"id"`
		EventID    string `json:"event_id"`
		Phase      string `json:"phase"`
		Step       string `json:"step"`
		Outcome    string `json:"outcome"`
		DurationMS int64  `json:"duration_ms"`
	} `json:"items"`
	NextCursor *string `json:"next_cursor"`
}

type resultTestDetail struct {
	Booking struct {
		Status string `json:"status"`
		Result *struct {
			RedirectURL  string `json:"redirect_url"`
			PermitPDFURL string `json:"permit_pdf_url"`
			AmountPaise  int64  `json:"amount_paise"`
		} `json:"result"`
	} `json:"booking"`
}

func TestBookingLogsHTTP(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "logs-admin", "logs-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "logs-agent", "logs-agent@example.com", model.RoleAgent, testPassword, nil)
	other := seedStaff(t, e, "logs-other", "logs-other@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	oc := e.signIn(t, other.ID)
	created := createBooking(t, e, ac, agent.ID)
	path := "/api/v1/bookings/" + created.Booking.ID + "/logs"

	expectError(t, e.send(t, apiRequest{method: http.MethodGet, path: path}), 401, "unauthenticated")
	expectStatus(t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: oc}), 404)
	for _, statement := range []string{
		`INSERT INTO booking_logs (booking_id, event_id, phase, step, outcome, duration_ms)
			VALUES ('` + created.Booking.ID + `', 'event-1', 'open', 'open-site', 'opened', 12)`,
		`INSERT INTO booking_logs (booking_id, event_id, phase, step, outcome, duration_ms)
			VALUES ('` + created.Booking.ID + `', 'event-2', 'book', 'submit', 'booked', 34)`,
	} {
		if _, err := e.database.Exec(statement); err != nil {
			t.Fatalf("seed log: %v", err)
		}
	}

	first := e.send(t, apiRequest{method: http.MethodGet, path: path + "?limit=1", cookie: ac})
	expectStatus(t, first, http.StatusOK)
	if first.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("run logs response is cacheable")
	}
	page := decodeBody[runLogTestPage](t, first)
	if len(page.Items) != 1 || page.Items[0].EventID != "event-1" || page.NextCursor == nil {
		t.Fatalf("first page = %#v", page)
	}
	second := e.send(t, apiRequest{method: http.MethodGet, path: path + "?limit=1&cursor=" + *page.NextCursor, cookie: gc})
	expectStatus(t, second, http.StatusOK)
	page = decodeBody[runLogTestPage](t, second)
	if len(page.Items) != 1 || page.Items[0].EventID != "event-2" || page.Items[0].DurationMS != 34 || page.NextCursor != nil {
		t.Fatalf("second page = %#v", page)
	}
	expectStatus(t, e.send(t, apiRequest{method: http.MethodGet, path: path + "?limit=101", cookie: ac}), 422)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodGet, path: path + "?cursor=bad!", cookie: ac}), 422)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPost, path: path, cookie: ac, body: "{}"}), http.StatusNotFound)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPut, path: path, cookie: ac, body: "{}"}), http.StatusNotFound)

	expectStatus(t, e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/bookings/" + created.Booking.ID, cookie: ac,
		body: `{"expected_revision":1,"status":"PERMIT"}`}), http.StatusBadRequest)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/bookings/" + created.Booking.ID, cookie: ac,
		body: `{"expected_revision":1,"result":{"amount_paise":1}}`}), http.StatusBadRequest)

	body := `{"expected_revision":1,"agent_id":"` + other.ID + `"}`
	expectStatus(t, e.send(t, apiRequest{method: http.MethodPatch, path: "/api/v1/bookings/" + created.Booking.ID, cookie: ac, body: body}), 200)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: gc}), 404)
	expectStatus(t, e.send(t, apiRequest{method: http.MethodGet, path: path, cookie: oc}), 200)
}

func TestBookingDetailResultHTTP(t *testing.T) {
	e := newAPIEnvironment(t)
	admin := seedStaff(t, e, "result-admin", "result-admin@example.com", model.RoleAdmin, testPassword, nil)
	agent := seedStaff(t, e, "result-agent", "result-agent@example.com", model.RoleAgent, testPassword, nil)
	ac := e.signIn(t, admin.ID)
	gc := e.signIn(t, agent.ID)
	created := createBooking(t, e, ac, agent.ID)
	id := created.Booking.ID
	if _, err := e.database.Exec(`UPDATE bookings SET status = 'PERMIT' WHERE id = $1`, id); err != nil {
		t.Fatalf("set PERMIT: %v", err)
	}
	if _, err := e.database.Exec(`INSERT INTO booking_results (booking_id, redirect_url, permit_pdf_url, amount_paise)
		VALUES ($1, 'https://provider.example/booking/1', 'https://provider.example/permit/1.pdf', 9900)`, id); err != nil {
		t.Fatalf("seed result: %v", err)
	}

	detail := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings/" + id, cookie: gc})
	expectStatus(t, detail, http.StatusOK)
	view := decodeBody[resultTestDetail](t, detail)
	if view.Booking.Status != "PERMIT" || view.Booking.Result == nil ||
		view.Booking.Result.AmountPaise != 9900 ||
		view.Booking.Result.RedirectURL != "https://provider.example/booking/1" ||
		view.Booking.Result.PermitPDFURL != "https://provider.example/permit/1.pdf" {
		t.Fatalf("detail = %#v", view)
	}

	list := e.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/bookings", cookie: ac})
	expectStatus(t, list, http.StatusOK)
	if strings.Contains(list.Body.String(), "redirect_url") || strings.Contains(list.Body.String(), "permit_pdf_url") {
		t.Fatalf("list leaked result data: %s", list.Body.String())
	}
}
