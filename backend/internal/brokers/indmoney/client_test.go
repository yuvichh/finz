package indmoney

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"finz/internal/store"
)

func TestSyncIndianAndUS(t *testing.T) {
	in := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/portfolio/holdings" {
			t.Errorf("path %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "tok" {
			t.Errorf("auth")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": []map[string]any{
			{"symbol": "RELIANCE", "total_qty": 5, "avg_price": 2500.25},
		}})
	}))
	t.Cleanup(in.Close)
	us := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("is_active") != "true" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": map[string]any{
			"holdings": []map[string]any{{"symbol": "AAPL", "quantity": 1.5, "avg_price": 180.5, "is_active": true}},
			"has_more": false,
		}})
	}))
	t.Cleanup(us.Close)
	t.Setenv("FINZ_INDSTOCKS_BASE", in.URL)
	t.Setenv("FINZ_INDMONEY_GLOBAL_BASE", us.URL)

	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "finz.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	if err := SaveToken(ctx, st, "tok"); err != nil {
		t.Fatal(err)
	}
	res, err := Sync(ctx, st)
	if err != nil {
		t.Fatal(err)
	}
	if res.HoldingsUpserted != 2 {
		t.Fatalf("upserted %d", res.HoldingsUpserted)
	}
	var sawINR, sawUSD bool
	for _, h := range res.Holdings {
		if h.Symbol == "RELIANCE" && h.Currency == "INR" && h.Market == "IN" {
			sawINR = true
		}
		if h.Symbol == "AAPL" && h.Currency == "USD" && h.Market == "US" && h.AvgBuyPriceMinor == 18050 {
			sawUSD = true
		}
	}
	if !sawINR || !sawUSD {
		t.Fatalf("holdings %+v", res.Holdings)
	}
}
