package api

import (
	"bytes"
	"net/http"
	"testing"
)

func TestBrokersAndImportsREST(t *testing.T) {
	h := testHandler(t)
	_ = doJSON(t, h, http.MethodPost, "/v1/dev/seed", "test-token", map[string]any{})

	creds := doJSON(t, h, http.MethodPut, "/v1/brokers/zerodha/credentials", "test-token", map[string]any{
		"api_key": "kite-key", "api_secret": "kite-secret-value",
	})
	if creds.Code != 200 {
		t.Fatalf("creds %d %s", creds.Code, creds.Body.String())
	}
	if bytes.Contains(creds.Body.Bytes(), []byte("kite-secret-value")) {
		t.Fatalf("secret leaked: %s", creds.Body.String())
	}
	login := doJSON(t, h, http.MethodGet, "/v1/brokers/zerodha/login-url", "test-token", nil)
	if login.Code != 200 || !bytes.Contains(login.Body.Bytes(), []byte("api_key=kite-key")) {
		t.Fatalf("login-url %d %s", login.Code, login.Body.String())
	}

	alert := doJSON(t, h, http.MethodPost, "/v1/imports/email-alert", "test-token", map[string]any{
		"text": "INR 199.00 debited from A/c XX9999 on 22-12-26. Info: UPI/9/Zomato", "commit": false,
	})
	if alert.Code != 200 {
		t.Fatalf("alert %d %s", alert.Code, alert.Body.String())
	}

	csv := doJSON(t, h, http.MethodPost, "/v1/imports/csv/preview", "test-token", map[string]any{
		"csv": "Date,Wallet,Type,Category name,Amount,Currency,Note\n2026-12-21,SBI,Expense,Food,-80.00,INR,Tea\n",
	})
	if csv.Code != 200 {
		t.Fatalf("csv preview %d %s", csv.Code, csv.Body.String())
	}

	vested := doJSON(t, h, http.MethodPost, "/v1/brokers/vested/import", "test-token", map[string]any{
		"csv": "Symbol,Quantity,Average Price\nMSFT,1.5,400.00\n", "commit": true,
	})
	if vested.Code != 200 {
		t.Fatalf("vested %d %s", vested.Code, vested.Body.String())
	}

	nw := doJSON(t, h, http.MethodGet, "/v1/portfolio/breakdown", "test-token", nil)
	if nw.Code != 200 {
		t.Fatalf("breakdown %d %s", nw.Code, nw.Body.String())
	}
}
