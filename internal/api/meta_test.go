package api_test

import (
	"net/http"
	"testing"

	"github.com/yash91989201/corbett-booking-be/internal/brand"
)

func TestMetaNamesTheProjectAndTheSupportAddress(t *testing.T) {
	environment := newAPIEnvironment(t)

	recorder := environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/meta"})

	expectStatus(t, recorder, http.StatusOK)
	body := decodeBody[map[string]string](t, recorder)
	if len(body) != 2 || body["name"] != brand.Name || body["support_email"] != testSupportEmail {
		t.Fatalf("body = %v", body)
	}
}
