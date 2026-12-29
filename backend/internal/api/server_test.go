package api

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestOpenAPIAndAuth(t *testing.T) {
	h := testHandler(t)
	rec := doJSON(t, h, http.MethodGet, "/openapi.json", "", nil)
	if rec.Code != 200 {
		t.Fatalf("openapi status %d %s", rec.Code, rec.Body.String())
	}
	var spec map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	if spec["openapi"] == nil {
		t.Fatalf("missing openapi version: %s", rec.Body.String())
	}
	unauth := doJSON(t, h, http.MethodGet, "/v1/dashboard", "", nil)
	if unauth.Code != 401 {
		t.Fatalf("expected 401, got %d", unauth.Code)
	}
}

func TestHealthz(t *testing.T) {
	h := testHandler(t)
	rec := doJSON(t, h, http.MethodGet, "/healthz", "", nil)
	if rec.Code != 200 {
		t.Fatalf("healthz %d %s", rec.Code, rec.Body.String())
	}
	ready := doJSON(t, h, http.MethodGet, "/readyz", "", nil)
	if ready.Code != 200 {
		t.Fatalf("readyz %d %s", ready.Code, ready.Body.String())
	}
}
