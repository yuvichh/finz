package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"finz/internal/brokers/indmoney"
	"finz/internal/brokers/zerodha"
	"finz/internal/domain"
	"finz/internal/imports"
	"finz/internal/market"
	"finz/internal/models"
	"finz/internal/store"
)

type Server struct {
	Store   store.Store
	Service *domain.Service
	Market  *market.Service
}

func New(st store.Store) *Server {
	return NewWithMarket(st, market.New(st, nil))
}

func NewWithMarket(st store.Store, m *market.Service) *Server {
	if m == nil {
		m = market.New(st, nil)
	}
	return &Server{Store: st, Service: domain.New(st), Market: m}
}

type rpcReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcErr struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResp struct {
	JSONRPC string  `json:"jsonrpc"`
	ID      any     `json:"id"`
	Result  any     `json:"result,omitempty"`
	Error   *rpcErr `json:"error,omitempty"`
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":             "finz",
			"transport":        "streamable-http",
			"protocolVersions": []string{"2025-03-26", "2025-06-18", "2025-11-25"},
		})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var req rpcReq
	if err := json.Unmarshal(body, &req); err != nil {
		writeRPC(w, rpcResp{JSONRPC: "2.0", Error: &rpcErr{Code: -32700, Message: "parse error"}})
		return
	}
	if req.Method == "notifications/initialized" || strings.HasPrefix(req.Method, "notifications/") {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	result, rpcError := s.dispatch(r.Context(), req)
	resp := rpcResp{JSONRPC: "2.0", ID: req.ID, Result: result, Error: rpcError}
	writeRPC(w, resp)
}

func writeRPC(w http.ResponseWriter, resp rpcResp) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) dispatch(ctx context.Context, req rpcReq) (any, *rpcErr) {
	switch req.Method {
	case "initialize":
		return map[string]any{
			"protocolVersion": "2025-03-26",
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "finz", "version": "1.0.0"},
			"instructions":    "Finz personal finance tools. Amounts are integer minor units (paise for INR).",
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": toolList()}, nil
	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, &rpcErr{Code: -32602, Message: "invalid params"}
		}
		text, err := s.callTool(ctx, p.Name, p.Arguments)
		if err != nil {
			return map[string]any{
				"content": []map[string]any{{"type": "text", "text": err.Error()}},
				"isError": true,
			}, nil
		}
		return map[string]any{
			"content": []map[string]any{{"type": "text", "text": text}},
			"isError": false,
		}, nil
	default:
		return nil, &rpcErr{Code: -32601, Message: "method not found"}
	}
}

func toolList() []map[string]any {
	obj := func(props map[string]any, required ...string) map[string]any {
		schema := map[string]any{"type": "object", "properties": props}
		if len(required) > 0 {
			schema["required"] = required
		}
		return schema
	}
	str := map[string]any{"type": "string"}
	num := map[string]any{"type": "integer"}
	return []map[string]any{
		{"name": "get_dashboard", "description": "Safe-to-Spend dashboard with floor, payday runway, month spend, and upcoming dues.", "inputSchema": obj(map[string]any{})},
		{"name": "get_safe_to_spend", "description": "Return the current Safe-to-Spend amount in paise.", "inputSchema": obj(map[string]any{})},
		{"name": "add_transaction", "description": "Add a spend or income. amount_minor is paise; expenses may be sent as positive amounts with type=expense. Repeat the same client_id to avoid duplicates.", "inputSchema": obj(map[string]any{"account_id": str, "amount_minor": num, "type": str, "category": str, "note": str, "occurred_on": str, "client_id": str}, "account_id", "amount_minor", "type")},
		{"name": "update_transaction", "description": "Edit or recategorize an existing transaction.", "inputSchema": obj(map[string]any{"id": str, "account_id": str, "amount_minor": num, "type": str, "category": str, "note": str, "occurred_on": str}, "id")},
		{"name": "list_transactions", "description": "List transactions, optionally filtered by month, account, category, or type.", "inputSchema": obj(map[string]any{"month": str, "account_id": str, "category": str, "type": str})},
		{"name": "preview_bank_checkin", "description": "Preview reconciliation for reported bank balances.", "inputSchema": obj(map[string]any{"balances": map[string]any{"type": "array"}}, "balances")},
		{"name": "commit_bank_checkin", "description": "Commit a bank check-in, writing miscellaneous adjustments so balances match to the paisa.", "inputSchema": obj(map[string]any{"balances": map[string]any{"type": "array"}, "notes": str}, "balances")},
		{"name": "update_savings_floor", "description": "Record a first-class savings floor change. Never treated as income.", "inputSchema": obj(map[string]any{"new_amount_minor": num, "reason": str, "date": str}, "new_amount_minor")},
		{"name": "check_affordability", "description": "Can I buy this? Returns post-purchase Safe-to-Spend, runway, and verdict.", "inputSchema": obj(map[string]any{"amount_minor": num}, "amount_minor")},
		{"name": "get_net_worth", "description": "Net worth broken down by banks, cash, FDs/RDs, Indian stocks, US stocks, and liabilities.", "inputSchema": obj(map[string]any{})},
		{"name": "list_deposits", "description": "List FDs and RDs with accrued and maturity values.", "inputSchema": obj(map[string]any{})},
		{"name": "close_deposit", "description": "Close an FD or RD. Optionally credit a bank or cash account with the closed value.", "inputSchema": obj(map[string]any{"id": str, "closed_on": str, "closed_value_minor": num, "credit_account_id": str}, "id")},
		{"name": "contribute_savings_goal", "description": "Add a contribution to a savings goal. Does not move account balances.", "inputSchema": obj(map[string]any{"id": str, "amount_minor": num}, "id", "amount_minor")},
		{"name": "list_commitments", "description": "List monthly bills and EMIs with paid/unpaid status.", "inputSchema": obj(map[string]any{"month": str})},
		{"name": "sync_broker", "description": "Sync Zerodha or INDmoney holdings into Finz.", "inputSchema": obj(map[string]any{"broker": str}, "broker")},
		{"name": "refresh_market_prices", "description": "Refresh tracked stock quotes and the USD/INR FX rate.", "inputSchema": obj(map[string]any{})},
		{"name": "import_email_alert", "description": "Parse a bank, UPI, or card alert email. Set commit=true to log the transaction.", "inputSchema": obj(map[string]any{"text": str, "account_id": str, "commit": map[string]any{"type": "boolean"}}, "text")},
		{"name": "get_portfolio_breakdown", "description": "Holdings grouped by broker and IN vs US, with P&L in INR and USD.", "inputSchema": obj(map[string]any{})},
	}
}

func (s *Server) callTool(ctx context.Context, name string, args map[string]any) (string, error) {
	if args == nil {
		args = map[string]any{}
	}
	var payload any
	var err error
	switch name {
	case "get_dashboard":
		payload, err = s.Service.Dashboard(ctx)
	case "get_safe_to_spend":
		var d models.Dashboard
		d, err = s.Service.Dashboard(ctx)
		payload = map[string]any{"safe_to_spend_minor": d.SafeToSpendMinor, "current_floor_minor": d.CurrentFloorMinor, "liquid_included_minor": d.LiquidIncludedMinor}
	case "add_transaction":
		t := models.Transaction{
			AccountID:   strArg(args, "account_id"),
			AmountMinor: intArg(args, "amount_minor"),
			Type:        models.TxnType(strArg(args, "type")),
			Category:    strArg(args, "category"),
			Note:        strArg(args, "note"),
			OccurredOn:  strArg(args, "occurred_on"),
			ClientID:    strArg(args, "client_id"),
		}
		payload, err = s.Service.ApplyTransaction(ctx, t, true, nil)
	case "update_transaction":
		id := strArg(args, "id")
		var prev models.Transaction
		prev, err = s.Store.GetTransaction(ctx, id)
		if err != nil {
			return "", err
		}
		next := prev
		if v := strArg(args, "account_id"); v != "" {
			next.AccountID = v
		}
		if _, ok := args["amount_minor"]; ok {
			next.AmountMinor = intArg(args, "amount_minor")
		}
		if v := strArg(args, "type"); v != "" {
			next.Type = models.TxnType(v)
		}
		if v, ok := args["category"]; ok {
			next.Category = fmt.Sprint(v)
		}
		if v, ok := args["note"]; ok {
			next.Note = fmt.Sprint(v)
		}
		if v := strArg(args, "occurred_on"); v != "" {
			next.OccurredOn = v
		}
		payload, err = s.Service.ApplyTransaction(ctx, next, false, &prev)
	case "list_transactions":
		payload, err = s.Store.ListTransactions(ctx, models.TransactionFilter{
			Month: strArg(args, "month"), AccountID: strArg(args, "account_id"), Category: strArg(args, "category"), Type: strArg(args, "type"),
		})
	case "preview_bank_checkin":
		payload, err = s.Service.PreviewCheckin(ctx, parseBalances(args["balances"]), parseFloor(args["floor_change"]))
	case "commit_bank_checkin":
		payload, err = s.Service.CommitCheckin(ctx, parseBalances(args["balances"]), parseFloor(args["floor_change"]), strArg(args, "notes"))
	case "update_savings_floor":
		payload, err = s.Service.RecordFloorChange(ctx, models.FloorChangeInput{NewAmountMinor: intArg(args, "new_amount_minor"), Reason: strArg(args, "reason"), Date: strArg(args, "date")})
	case "check_affordability":
		payload, err = s.Service.Affordability(ctx, intArg(args, "amount_minor"))
	case "get_net_worth":
		payload, err = s.Service.NetWorth(ctx)
	case "list_deposits":
		payload, err = s.Service.ListDeposits(ctx)
	case "close_deposit":
		var closed *int64
		if _, ok := args["closed_value_minor"]; ok {
			v := intArg(args, "closed_value_minor")
			closed = &v
		}
		payload, err = s.Service.CloseDeposit(ctx, strArg(args, "id"), strArg(args, "closed_on"), closed, strArg(args, "credit_account_id"))
	case "contribute_savings_goal":
		payload, err = s.Service.ContributeGoal(ctx, strArg(args, "id"), intArg(args, "amount_minor"))
	case "list_commitments":
		payload, err = s.Store.ListCommitments(ctx, strArg(args, "month"))
	case "sync_broker":
		broker := strings.ToLower(strArg(args, "broker"))
		switch broker {
		case "zerodha":
			payload, err = zerodha.Sync(ctx, s.Store)
		case "indmoney", "indstocks":
			payload, err = indmoney.Sync(ctx, s.Store)
		default:
			return "", fmt.Errorf("broker must be zerodha or indmoney")
		}
	case "refresh_market_prices":
		payload, err = s.Market.Refresh(ctx)
	case "import_email_alert":
		commit := false
		if v, ok := args["commit"].(bool); ok {
			commit = v
		}
		payload, err = imports.HandleAlert(ctx, s.Store, s.Service, strArg(args, "text"), strArg(args, "account_id"), commit)
	case "get_portfolio_breakdown":
		payload, err = s.Service.PortfolioBreakdown(ctx)
	default:
		return "", fmt.Errorf("unknown tool %s", name)
	}
	if err != nil {
		return "", err
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func strArg(args map[string]any, key string) string {
	v, ok := args[key]
	if !ok || v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func intArg(args map[string]any, key string) int64 {
	v, ok := args[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case json.Number:
		i, _ := n.Int64()
		return i
	default:
		var i int64
		_, _ = fmt.Sscan(fmt.Sprint(v), &i)
		return i
	}
}

func parseBalances(v any) []domain.CheckinBalanceInput {
	raw, _ := json.Marshal(v)
	var out []domain.CheckinBalanceInput
	_ = json.Unmarshal(raw, &out)
	return out
}

func parseFloor(v any) *models.FloorChangeInput {
	if v == nil {
		return nil
	}
	raw, _ := json.Marshal(v)
	var in models.FloorChangeInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil
	}
	return &in
}
