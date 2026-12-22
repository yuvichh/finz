package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"finz/internal/auth"
	"finz/internal/mcp"
	"finz/internal/store"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "finz.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	s := New(st, true)
	s.Router.Handle("/mcp", mcp.New(st))
	return auth.Middleware("test-token", auth.SkipPublic)(s.Router)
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

func TestRESTFlow(t *testing.T) {
	h := testHandler(t)
	seed := doJSON(t, h, http.MethodPost, "/v1/dev/seed", "test-token", map[string]any{})
	if seed.Code != 200 {
		t.Fatalf("seed %d %s", seed.Code, seed.Body.String())
	}
	dash := doJSON(t, h, http.MethodGet, "/v1/dashboard", "test-token", nil)
	if dash.Code != 200 {
		t.Fatalf("dashboard %d %s", dash.Code, dash.Body.String())
	}
	var d map[string]any
	if err := json.Unmarshal(dash.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if _, ok := d["safe_to_spend_minor"]; !ok {
		t.Fatalf("dashboard body %s", dash.Body.String())
	}

	accts := doJSON(t, h, http.MethodGet, "/v1/accounts", "test-token", nil)
	if accts.Code != 200 {
		t.Fatalf("accounts %d %s", accts.Code, accts.Body.String())
	}
	var list struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(accts.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) == 0 {
		t.Fatal("expected seeded accounts")
	}
	accountID, _ := list.Items[0]["id"].(string)

	created := doJSON(t, h, http.MethodPost, "/v1/transactions", "test-token", map[string]any{
		"account_id": accountID, "amount_minor": 25000, "type": "expense", "category": "Food", "note": "lunch",
	})
	if created.Code != 200 {
		t.Fatalf("create txn %d %s", created.Code, created.Body.String())
	}
	var txn map[string]any
	_ = json.Unmarshal(created.Body.Bytes(), &txn)
	id, _ := txn["id"].(string)
	patched := doJSON(t, h, http.MethodPatch, "/v1/transactions/"+id, "test-token", map[string]any{"category": "Dining"})
	if patched.Code != 200 {
		t.Fatalf("patch txn %d %s", patched.Code, patched.Body.String())
	}

	floor := doJSON(t, h, http.MethodPost, "/v1/floor", "test-token", map[string]any{"new_amount_minor": 5500000, "reason": "raise buffer"})
	if floor.Code != 200 {
		t.Fatalf("floor %d %s", floor.Code, floor.Body.String())
	}
	aff := doJSON(t, h, http.MethodPost, "/v1/affordability-check", "test-token", map[string]any{"amount_minor": 100000})
	if aff.Code != 200 {
		t.Fatalf("afford %d %s", aff.Code, aff.Body.String())
	}
	nw := doJSON(t, h, http.MethodGet, "/v1/net-worth", "test-token", nil)
	if nw.Code != 200 {
		t.Fatalf("net worth %d %s", nw.Code, nw.Body.String())
	}
	deps := doJSON(t, h, http.MethodGet, "/v1/deposits", "test-token", nil)
	if deps.Code != 200 {
		t.Fatalf("deposits %d %s", deps.Code, deps.Body.String())
	}

	preview := doJSON(t, h, http.MethodPost, "/v1/checkins/preview", "test-token", map[string]any{
		"balances": []map[string]any{{"account_id": accountID, "reported_balance_minor": 10000000}},
	})
	if preview.Code != 200 {
		t.Fatalf("preview %d %s", preview.Code, preview.Body.String())
	}
}

func TestMCPTools(t *testing.T) {
	h := testHandler(t)
	_ = doJSON(t, h, http.MethodPost, "/v1/dev/seed", "test-token", map[string]any{})

	initRec := doJSON(t, h, http.MethodPost, "/mcp", "test-token", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "initialize",
		"params": map[string]any{"protocolVersion": "2025-03-26", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"}},
	})
	if initRec.Code != 200 {
		t.Fatalf("initialize %d %s", initRec.Code, initRec.Body.String())
	}

	list := doJSON(t, h, http.MethodPost, "/mcp", "test-token", map[string]any{
		"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": map[string]any{},
	})
	if list.Code != 200 {
		t.Fatalf("tools/list %d %s", list.Code, list.Body.String())
	}
	if !bytes.Contains(list.Body.Bytes(), []byte("get_dashboard")) || !bytes.Contains(list.Body.Bytes(), []byte("check_affordability")) {
		t.Fatalf("missing tools: %s", list.Body.String())
	}

	call := doJSON(t, h, http.MethodPost, "/mcp", "test-token", map[string]any{
		"jsonrpc": "2.0", "id": 3, "method": "tools/call",
		"params": map[string]any{"name": "get_safe_to_spend", "arguments": map[string]any{}},
	})
	if call.Code != 200 {
		t.Fatalf("tools/call %d %s", call.Code, call.Body.String())
	}
	if !bytes.Contains(call.Body.Bytes(), []byte("safe_to_spend_minor")) {
		t.Fatalf("tool result %s", call.Body.String())
	}

	unauth := doJSON(t, h, http.MethodPost, "/mcp", "", map[string]any{"jsonrpc": "2.0", "id": 4, "method": "tools/list"})
	if unauth.Code != 401 {
		t.Fatalf("mcp unauth %d", unauth.Code)
	}
}
