package market

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"finz/internal/models"
	"finz/internal/store"
)

func TestRefreshUpdatesPriceNotCostBasis(t *testing.T) {
	quotes := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"chart": map[string]any{"result": []map[string]any{
				{"meta": map[string]any{"regularMarketPrice": 190.25, "currency": "USD"}},
			}},
		})
	}))
	t.Cleanup(quotes.Close)
	fx := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"rates": map[string]any{"INR": 84.12}})
	}))
	t.Cleanup(fx.Close)

	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "finz.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	orig := int64(17200)
	created, err := st.CreateHolding(ctx, models.Holding{
		Broker: "vested", Symbol: "AAPL", Market: "US", Quantity: 2, AvgBuyPriceMinor: orig, Currency: "USD",
	})
	if err != nil {
		t.Fatal(err)
	}
	p := &PublicProvider{HTTP: quotes.Client(), QuoteBase: quotes.URL, FXBase: fx.URL}
	svc := New(st, p)
	res, err := svc.Refresh(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if res.Updated != 1 {
		t.Fatalf("updated %d", res.Updated)
	}
	if res.FX.RateMicros != 84120000 {
		t.Fatalf("fx %d", res.FX.RateMicros)
	}
	got, err := st.GetHolding(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.AvgBuyPriceMinor != orig {
		t.Fatalf("cost basis overwritten: %d", got.AvgBuyPriceMinor)
	}
	if got.LatestPriceMinor == nil || *got.LatestPriceMinor != 19025 {
		t.Fatalf("latest %+v", got.LatestPriceMinor)
	}
}

func TestRefreshOfflineFallback(t *testing.T) {
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "finz.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	price := int64(15000)
	if _, err := st.CreateHolding(ctx, models.Holding{
		Broker: "zerodha", Symbol: "INFY", Market: "IN", Quantity: 1, AvgBuyPriceMinor: 14000, Currency: "INR", LatestPriceMinor: &price,
	}); err != nil {
		t.Fatal(err)
	}
	p := &PublicProvider{HTTP: &http.Client{}, QuoteBase: "http://127.0.0.1:1", FXBase: "http://127.0.0.1:1"}
	svc := New(st, p)
	res, err := svc.Refresh(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Offline || !res.UsedCache {
		t.Fatalf("expected offline cache %+v", res)
	}
	if res.FX.RateMicros == 0 {
		t.Fatal("expected cached fx")
	}
}
