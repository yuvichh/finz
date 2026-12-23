package zerodha

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"finz/internal/store"
)

func TestChecksumAndLoginURL(t *testing.T) {
	got := Checksum("key", "req", "secret")
	if len(got) != 64 {
		t.Fatalf("checksum %s", got)
	}
	c := &Client{LoginBase: "https://kite.zerodha.com"}
	u := c.LoginURL("abc")
	if !strings.Contains(u, "api_key=abc") || !strings.Contains(u, "v=3") {
		t.Fatalf("login url %s", u)
	}
}

func TestSyncWithMockKite(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/session/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("checksum") != Checksum("k", "reqtok", "s") {
			t.Errorf("bad checksum")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": map[string]any{"access_token": "daily-token", "user_id": "AB1234"}})
	})
	mux.HandleFunc("/portfolio/holdings", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token k:daily-token" {
			t.Errorf("auth %s", r.Header.Get("Authorization"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{
			{"tradingsymbol": "INFY", "exchange": "NSE", "quantity": 10, "average_price": 1500.5, "last_price": 1600.0},
		}})
	})
	mux.HandleFunc("/portfolio/positions", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"net": []map[string]any{
			{"tradingsymbol": "TCS", "exchange": "NSE", "quantity": 2, "average_price": 3500.0, "last_price": 3600.0, "product": "CNC"},
		}, "day": []any{}}})
	})
	mux.HandleFunc("/user/margins", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"equity": map[string]any{"available": map[string]any{"cash": 1234.56}, "net": 1234.56}}})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	t.Setenv("FINZ_KITE_API_BASE", srv.URL)
	t.Setenv("FINZ_KITE_LOGIN_BASE", srv.URL)

	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "finz.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	if err := SaveCredentials(ctx, st, "k", "s"); err != nil {
		t.Fatal(err)
	}
	raw, err := st.GetSecret(ctx, secretAPISecret)
	if err != nil || string(raw) != "s" {
		t.Fatalf("secret roundtrip %s %v", raw, err)
	}
	if err := ExchangeAndStore(ctx, st, "reqtok", ""); err != nil {
		t.Fatal(err)
	}
	res, err := Sync(ctx, st)
	if err != nil {
		t.Fatal(err)
	}
	if res.HoldingsUpserted != 2 {
		t.Fatalf("upserted %d", res.HoldingsUpserted)
	}
	if res.CashMinor == nil || *res.CashMinor != 123456 {
		t.Fatalf("cash %+v", res.CashMinor)
	}
	status := GetStatus(ctx, st)
	if !status.HasAccessToken || status.APIKeyHint == "k" {
		t.Fatalf("status leaked key: %+v", status)
	}
}
