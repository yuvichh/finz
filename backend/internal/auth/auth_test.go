package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimitFailedAuth(t *testing.T) {
	limiter := NewLimiter(3, time.Minute)
	h := Middleware("secret-token", SkipPublic, limiter)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/v1/dashboard", nil)
		req.RemoteAddr = "203.0.113.10:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: got %d", i, rec.Code)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/v1/dashboard", nil)
	req.RemoteAddr = "203.0.113.10:1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", rec.Code)
	}

	ok := httptest.NewRequest(http.MethodGet, "/v1/dashboard", nil)
	ok.RemoteAddr = "203.0.113.10:1234"
	ok.Header.Set("Authorization", "Bearer secret-token")
	okRec := httptest.NewRecorder()
	h.ServeHTTP(okRec, ok)
	if okRec.Code != http.StatusTooManyRequests {
		t.Fatalf("locked out client should stay limited, got %d", okRec.Code)
	}
}

func TestHealthzSkipsAuth(t *testing.T) {
	h := Middleware("secret-token", SkipPublic, NewLimiter(1, time.Minute))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("healthz %d", rec.Code)
	}
}
