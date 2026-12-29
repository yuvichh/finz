package api

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestReadyAndIdempotentSpend(t *testing.T) {
	h := testHandler(t)
	ready := doJSON(t, h, http.MethodGet, "/readyz", "", nil)
	if ready.Code != 200 {
		t.Fatalf("readyz %d %s", ready.Code, ready.Body.String())
	}

	acct := doJSON(t, h, http.MethodPost, "/v1/accounts", "test-token", map[string]any{
		"name": "Sample Cash", "type": "cash", "balance_minor": 500000, "include_in_safe_to_spend": true,
	})
	if acct.Code != 200 {
		t.Fatalf("account %d %s", acct.Code, acct.Body.String())
	}
	var createdAcct map[string]any
	_ = json.Unmarshal(acct.Body.Bytes(), &createdAcct)
	accountID, _ := createdAcct["id"].(string)

	body := map[string]any{
		"account_id": accountID, "amount_minor": 12500, "type": "expense", "category": "Food", "client_id": "spend-retry-1",
	}
	first := doJSON(t, h, http.MethodPost, "/v1/transactions", "test-token", body)
	second := doJSON(t, h, http.MethodPost, "/v1/transactions", "test-token", body)
	if first.Code != 200 || second.Code != 200 {
		t.Fatalf("txn %d %d %s %s", first.Code, second.Code, first.Body.String(), second.Body.String())
	}
	var a, b map[string]any
	_ = json.Unmarshal(first.Body.Bytes(), &a)
	_ = json.Unmarshal(second.Body.Bytes(), &b)
	if a["id"] != b["id"] {
		t.Fatalf("duplicate spend created: %v vs %v", a["id"], b["id"])
	}

	got := doJSON(t, h, http.MethodGet, "/v1/accounts/"+accountID, "test-token", nil)
	var after map[string]any
	_ = json.Unmarshal(got.Body.Bytes(), &after)
	if after["balance_minor"] != float64(487500) {
		t.Fatalf("balance after retry %v", after["balance_minor"])
	}
}

func TestGoalContributeAndDepositClose(t *testing.T) {
	h := testHandler(t)
	goal := doJSON(t, h, http.MethodPost, "/v1/savings-goals", "test-token", map[string]any{
		"name": "Emergency", "target_amount_minor": 10000000, "current_saved_minor": 100000, "monthly_contribution_minor": 50000,
	})
	if goal.Code != 200 {
		t.Fatalf("goal %d %s", goal.Code, goal.Body.String())
	}
	var g map[string]any
	_ = json.Unmarshal(goal.Body.Bytes(), &g)
	id, _ := g["id"].(string)
	contrib := doJSON(t, h, http.MethodPost, "/v1/savings-goals/"+id+"/contribute", "test-token", map[string]any{"amount_minor": 25000})
	if contrib.Code != 200 {
		t.Fatalf("contribute %d %s", contrib.Code, contrib.Body.String())
	}
	_ = json.Unmarshal(contrib.Body.Bytes(), &g)
	if g["current_saved_minor"] != float64(125000) {
		t.Fatalf("saved %v", g["current_saved_minor"])
	}

	dep := doJSON(t, h, http.MethodPost, "/v1/deposits", "test-token", map[string]any{
		"institution": "Sample Bank", "type": "fd", "principal_minor": 10000000, "annual_rate_bps": 700,
		"compounding_per_year": 4, "start_date": "2026-01-01", "maturity_date": "2027-01-01", "currency": "INR",
	})
	if dep.Code != 200 {
		t.Fatalf("deposit %d %s", dep.Code, dep.Body.String())
	}
	var d map[string]any
	_ = json.Unmarshal(dep.Body.Bytes(), &d)
	if d["maturity_value_minor"] == nil || d["maturity_value_minor"] == float64(0) {
		t.Fatalf("missing maturity value: %s", dep.Body.String())
	}
	depID, _ := d["id"].(string)
	closed := doJSON(t, h, http.MethodPost, "/v1/deposits/"+depID+"/close", "test-token", map[string]any{})
	if closed.Code != 200 {
		t.Fatalf("close %d %s", closed.Code, closed.Body.String())
	}
	_ = json.Unmarshal(closed.Body.Bytes(), &d)
	if d["status"] != "closed" {
		t.Fatalf("status %v", d["status"])
	}

	nw := doJSON(t, h, http.MethodGet, "/v1/net-worth", "test-token", nil)
	var n map[string]any
	_ = json.Unmarshal(nw.Body.Bytes(), &n)
	if n["deposits_minor"] != float64(0) {
		t.Fatalf("closed deposit still in net worth: %v", n["deposits_minor"])
	}
}

func TestDevSeedDisabled(t *testing.T) {
	h := testHandlerWithSeed(t, false)
	rec := doJSON(t, h, http.MethodPost, "/v1/dev/seed", "test-token", map[string]any{})
	if rec.Code != 403 {
		t.Fatalf("expected 403, got %d %s", rec.Code, rec.Body.String())
	}
}
