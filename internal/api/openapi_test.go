package api_test

import (
	"bufio"
	"bytes"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yash91989201/corbett-booking-be/internal/api"
)

var (
	openAPIPathLine   = regexp.MustCompile(`^  (/[^:]*):$`)
	openAPIMethodLine = regexp.MustCompile(`^    (get|post|put|patch|delete):$`)
	openAPITokenRole  = regexp.MustCompile(`^        - apiTokenAuth: \[(read|write)\]$`)
	pathParameter     = regexp.MustCompile(`\{[^}]+\}`)
)

// documentedOperations returns every "METHOD /path" of the OpenAPI document
// under /api/v1.
func documentedOperations(t *testing.T) []string {
	t.Helper()
	var operations []string
	currentPath := ""
	scanner := bufio.NewScanner(bytes.NewReader(api.OpenAPIDocument))
	for scanner.Scan() {
		line := scanner.Text()
		pathMatch := openAPIPathLine.FindStringSubmatch(line)
		if pathMatch != nil {
			currentPath = pathMatch[1]
			continue
		}
		if line != "" && !strings.HasPrefix(line, "    ") {
			currentPath = ""
			continue
		}
		methodMatch := openAPIMethodLine.FindStringSubmatch(line)
		if methodMatch != nil && strings.HasPrefix(currentPath, "/api/v1/") {
			operations = append(operations, strings.ToUpper(methodMatch[1])+" "+currentPath)
		}
	}
	err := scanner.Err()
	if err != nil {
		t.Fatal(err)
	}
	if len(operations) == 0 {
		t.Fatal("the OpenAPI document lists no operations under /api/v1")
	}
	return operations
}

// TestOpenAPIDocumentsEveryRoute keeps the router and the OpenAPI document
// in sync: every route has an operation and every operation has a route.
func TestOpenAPIDocumentsEveryRoute(t *testing.T) {
	environment := newAPIEnvironment(t)
	documented := documentedOperations(t)

	registered := make([]string, 0, len(environment.routes))
	for _, route := range environment.routes {
		if slices.Contains(registered, route.Pattern) {
			t.Errorf("route %q is registered twice", route.Pattern)
		}
		registered = append(registered, route.Pattern)
		if !strings.Contains(route.Pattern, " /api/v1/") {
			t.Errorf("route %q is not under /api/v1", route.Pattern)
		}
	}

	for _, pattern := range registered {
		if !slices.Contains(documented, pattern) {
			t.Errorf("route %q is missing from openapi.yaml", pattern)
		}
	}
	for _, operation := range documented {
		if !slices.Contains(registered, operation) {
			t.Errorf("openapi.yaml documents %q, but the router has no such route", operation)
		}
	}
}

// TestOpenAPIOperationsReachTheirRoute sends every documented operation
// through the router and checks that it reaches a route instead of the API
// not found handler.
func TestOpenAPIOperationsReachTheirRoute(t *testing.T) {
	environment := newAPIEnvironment(t)
	for _, operation := range documentedOperations(t) {
		method, path, _ := strings.Cut(operation, " ")
		path = pathParameter.ReplaceAllString(path, "unknown")
		recorder := environment.send(t, apiRequest{method: method, path: path})
		if recorder.Code == http.StatusMethodNotAllowed || strings.Contains(recorder.Body.String(), "The requested API endpoint does not exist.") {
			t.Errorf("%s did not reach a route: %d %s", operation, recorder.Code, recorder.Body.String())
		}
	}
}

func TestOpenAPIDocumentIsServed(t *testing.T) {
	environment := newAPIEnvironment(t)

	recorder := environment.send(t, apiRequest{method: http.MethodGet, path: "/api/v1/openapi.yaml"})

	expectStatus(t, recorder, http.StatusOK)
	contentType := recorder.Header().Get("Content-Type")
	if contentType != "application/yaml" {
		t.Fatalf("Content-Type = %q", contentType)
	}
	if !bytes.HasPrefix(recorder.Body.Bytes(), []byte("openapi: 3.1.0\n")) {
		t.Fatalf("body does not start with the OpenAPI version: %.40q", recorder.Body.String())
	}
}
