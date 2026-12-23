package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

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
	for _, name := range []string{"sync_broker", "refresh_market_prices", "import_email_alert", "get_portfolio_breakdown"} {
		if !bytes.Contains(list.Body.Bytes(), []byte(name)) {
			t.Fatalf("missing tool %s: %s", name, list.Body.String())
		}
	}
	var listed struct {
		Result struct {
			Tools []map[string]any `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Result.Tools) != 16 {
		t.Fatalf("expected 16 tools, got %d", len(listed.Result.Tools))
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

	alert := doJSON(t, h, http.MethodPost, "/mcp", "test-token", map[string]any{
		"jsonrpc": "2.0", "id": 5, "method": "tools/call",
		"params": map[string]any{"name": "import_email_alert", "arguments": map[string]any{
			"text": "INR 250.00 debited from A/c XX1111 on 22-12-26. Info: UPI/1/Swiggy", "commit": false,
		}},
	})
	if alert.Code != 200 || !bytes.Contains(alert.Body.Bytes(), []byte("amount_minor")) {
		t.Fatalf("import_email_alert %d %s", alert.Code, alert.Body.String())
	}
	port := doJSON(t, h, http.MethodPost, "/mcp", "test-token", map[string]any{
		"jsonrpc": "2.0", "id": 6, "method": "tools/call",
		"params": map[string]any{"name": "get_portfolio_breakdown", "arguments": map[string]any{}},
	})
	if port.Code != 200 || !bytes.Contains(port.Body.Bytes(), []byte("by_broker")) {
		t.Fatalf("get_portfolio_breakdown %d %s", port.Code, port.Body.String())
	}
}
