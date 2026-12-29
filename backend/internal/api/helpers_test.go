package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"finz/internal/auth"
	"finz/internal/mcp"
	"finz/internal/store"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	return testHandlerWithSeed(t, true)
}

func testHandlerWithSeed(t *testing.T, allowDevSeed bool) http.Handler {
	t.Helper()
	st := store.OpenForTest(t)
	t.Cleanup(func() { _ = st.Close() })
	s := New(st, allowDevSeed)
	s.Router.Handle("/mcp", mcp.NewWithMarket(st, s.Market))
	return auth.Middleware("test-token", auth.SkipPublic, nil)(s.Router)
}

func doJSON(t *testing.T, h http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rdr = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
