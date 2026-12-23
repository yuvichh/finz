package api

import (
	"context"
	"database/sql"
	"net/http"
	"strings"

	"finz/internal/clock"
	"finz/internal/domain"
	"finz/internal/market"
	"finz/internal/models"
	"finz/internal/seed"
	"finz/internal/store"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	Store        store.Store
	Service      *domain.Service
	Market       *market.Service
	AllowDevSeed bool
	API          huma.API
	Router       chi.Router
}

func New(st store.Store, allowDevSeed bool) *Server {
	r := chi.NewMux()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(cors)

	cfg := huma.DefaultConfig("Finz API", "1.0.0")
	cfg.Info.Description = "Personal finance API for Safe-to-Spend, bank check-ins, savings floors, deposits, net worth, broker sync, and imports. All money is integer minor units (paise/cents). Dates are IST."
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"bearer": {Type: "http", Scheme: "bearer", BearerFormat: "API token"},
	}
	api := humachi.New(r, cfg)
	s := &Server{Store: st, Service: domain.New(st), Market: market.New(st, nil), AllowDevSeed: allowDevSeed, API: api, Router: r}
	s.routes()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"service":"finz"}`))
	})
	return s
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, Mcp-Session-Id, MCP-Protocol-Version")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func notFound(err error) error {
	if err == sql.ErrNoRows {
		return huma.Error404NotFound("not found")
	}
	return huma.Error500InternalServerError("internal error", err)
}

type listBody[T any] struct {
	Items []T `json:"items"`
}

func wrapList[T any](items []T) *struct{ Body listBody[T] } {
	if items == nil {
		items = []T{}
	}
	return &struct{ Body listBody[T] }{Body: listBody[T]{Items: items}}
}

func (s *Server) routes() {
	sec := []map[string][]string{{"bearer": {}}}

	huma.Register(s.API, huma.Operation{OperationID: "get-dashboard", Method: http.MethodGet, Path: "/v1/dashboard", Summary: "Safe-to-Spend dashboard", Tags: []string{"Dashboard"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body models.Dashboard }, error) {
			d, err := s.Service.Dashboard(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Dashboard }{Body: d}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "list-accounts", Method: http.MethodGet, Path: "/v1/accounts", Summary: "List accounts", Tags: []string{"Accounts"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body listBody[models.Account] }, error) {
			items, err := s.Store.ListAccounts(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			return wrapList(items), nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "create-account", Method: http.MethodPost, Path: "/v1/accounts", Summary: "Create account", Tags: []string{"Accounts"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				Name                 string             `json:"name"`
				Type                 models.AccountType `json:"type"`
				Institution          string             `json:"institution,omitempty"`
				Currency             string             `json:"currency,omitempty"`
				BalanceMinor         int64              `json:"balance_minor"`
				IncludeInSafeToSpend *bool              `json:"include_in_safe_to_spend,omitempty"`
				StatementDay         *int               `json:"statement_day,omitempty"`
				DueDay               *int               `json:"due_day,omitempty"`
				Notes                string             `json:"notes,omitempty"`
			}
		}) (*struct{ Body models.Account }, error) {
			include := domain.DefaultIncludeSafeToSpend(in.Body.Type)
			if in.Body.IncludeInSafeToSpend != nil {
				include = *in.Body.IncludeInSafeToSpend
			}
			cur := in.Body.Currency
			if cur == "" {
				cur = "INR"
			}
			a, err := s.Store.CreateAccount(ctx, models.Account{
				Name: in.Body.Name, Type: in.Body.Type, Institution: in.Body.Institution, Currency: cur,
				BalanceMinor: in.Body.BalanceMinor, IncludeInSafeToSpend: include, StatementDay: in.Body.StatementDay, DueDay: in.Body.DueDay, Notes: in.Body.Notes,
			})
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Account }{Body: a}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "get-account", Method: http.MethodGet, Path: "/v1/accounts/{id}", Summary: "Get account", Tags: []string{"Accounts"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID string `path:"id"`
		}) (*struct{ Body models.Account }, error) {
			a, err := s.Store.GetAccount(ctx, in.ID)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Account }{Body: a}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "patch-account", Method: http.MethodPatch, Path: "/v1/accounts/{id}", Summary: "Update account", Tags: []string{"Accounts"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID   string `path:"id"`
			Body struct {
				Name                 *string             `json:"name,omitempty"`
				Type                 *models.AccountType `json:"type,omitempty"`
				Institution          *string             `json:"institution,omitempty"`
				Currency             *string             `json:"currency,omitempty"`
				BalanceMinor         *int64              `json:"balance_minor,omitempty"`
				IncludeInSafeToSpend *bool               `json:"include_in_safe_to_spend,omitempty"`
				StatementDay         *int                `json:"statement_day,omitempty"`
				DueDay               *int                `json:"due_day,omitempty"`
				Notes                *string             `json:"notes,omitempty"`
			}
		}) (*struct{ Body models.Account }, error) {
			a, err := s.Store.GetAccount(ctx, in.ID)
			if err != nil {
				return nil, notFound(err)
			}
			if in.Body.Name != nil {
				a.Name = *in.Body.Name
			}
			if in.Body.Type != nil {
				a.Type = *in.Body.Type
			}
			if in.Body.Institution != nil {
				a.Institution = *in.Body.Institution
			}
			if in.Body.Currency != nil {
				a.Currency = *in.Body.Currency
			}
			if in.Body.BalanceMinor != nil {
				a.BalanceMinor = *in.Body.BalanceMinor
			}
			if in.Body.IncludeInSafeToSpend != nil {
				a.IncludeInSafeToSpend = *in.Body.IncludeInSafeToSpend
			}
			if in.Body.StatementDay != nil {
				a.StatementDay = in.Body.StatementDay
			}
			if in.Body.DueDay != nil {
				a.DueDay = in.Body.DueDay
			}
			if in.Body.Notes != nil {
				a.Notes = *in.Body.Notes
			}
			a, err = s.Store.UpdateAccount(ctx, a)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Account }{Body: a}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "delete-account", Method: http.MethodDelete, Path: "/v1/accounts/{id}", Summary: "Delete account", Tags: []string{"Accounts"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID string `path:"id"`
		}) (*struct{}, error) {
			if err := s.Store.DeleteAccount(ctx, in.ID); err != nil {
				return nil, notFound(err)
			}
			return nil, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "list-transactions", Method: http.MethodGet, Path: "/v1/transactions", Summary: "List transactions", Tags: []string{"Transactions"}, Security: sec},
		func(ctx context.Context, in *struct {
			Month     string `query:"month"`
			AccountID string `query:"account_id"`
			Category  string `query:"category"`
			Type      string `query:"type"`
			Q         string `query:"q"`
		}) (*struct{ Body listBody[models.Transaction] }, error) {
			items, err := s.Store.ListTransactions(ctx, models.TransactionFilter{Month: in.Month, AccountID: in.AccountID, Category: in.Category, Type: in.Type, Query: in.Q})
			if err != nil {
				return nil, notFound(err)
			}
			return wrapList(items), nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "create-transaction", Method: http.MethodPost, Path: "/v1/transactions", Summary: "Create transaction", Tags: []string{"Transactions"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				AccountID   string         `json:"account_id"`
				AmountMinor int64          `json:"amount_minor"`
				Type        models.TxnType `json:"type"`
				Category    string         `json:"category,omitempty"`
				Note        string         `json:"note,omitempty"`
				OccurredOn  string         `json:"occurred_on,omitempty"`
			}
		}) (*struct{ Body models.Transaction }, error) {
			t, err := s.Service.ApplyTransaction(ctx, models.Transaction{
				AccountID: in.Body.AccountID, AmountMinor: in.Body.AmountMinor, Type: in.Body.Type, Category: in.Body.Category, Note: in.Body.Note, OccurredOn: in.Body.OccurredOn,
			}, true, nil)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body models.Transaction }{Body: t}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "patch-transaction", Method: http.MethodPatch, Path: "/v1/transactions/{id}", Summary: "Edit or recategorize a transaction", Tags: []string{"Transactions"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID   string `path:"id"`
			Body struct {
				AccountID   *string         `json:"account_id,omitempty"`
				AmountMinor *int64          `json:"amount_minor,omitempty"`
				Type        *models.TxnType `json:"type,omitempty"`
				Category    *string         `json:"category,omitempty"`
				Note        *string         `json:"note,omitempty"`
				OccurredOn  *string         `json:"occurred_on,omitempty"`
			}
		}) (*struct{ Body models.Transaction }, error) {
			prev, err := s.Store.GetTransaction(ctx, in.ID)
			if err != nil {
				return nil, notFound(err)
			}
			next := prev
			if in.Body.AccountID != nil {
				next.AccountID = *in.Body.AccountID
			}
			if in.Body.AmountMinor != nil {
				next.AmountMinor = *in.Body.AmountMinor
			}
			if in.Body.Type != nil {
				next.Type = *in.Body.Type
			}
			if in.Body.Category != nil {
				next.Category = *in.Body.Category
			}
			if in.Body.Note != nil {
				next.Note = *in.Body.Note
			}
			if in.Body.OccurredOn != nil {
				next.OccurredOn = *in.Body.OccurredOn
			}
			updated, err := s.Service.ApplyTransaction(ctx, next, false, &prev)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body models.Transaction }{Body: updated}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "delete-transaction", Method: http.MethodDelete, Path: "/v1/transactions/{id}", Summary: "Delete transaction", Tags: []string{"Transactions"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID string `path:"id"`
		}) (*struct{}, error) {
			if err := s.Service.DeleteTransaction(ctx, in.ID); err != nil {
				return nil, notFound(err)
			}
			return nil, nil
		})

	type checkinBody struct {
		Balances    []domain.CheckinBalanceInput `json:"balances"`
		FloorChange *models.FloorChangeInput     `json:"floor_change,omitempty"`
		Notes       string                       `json:"notes,omitempty"`
	}

	huma.Register(s.API, huma.Operation{OperationID: "preview-checkin", Method: http.MethodPost, Path: "/v1/checkins/preview", Summary: "Preview bank check-in reconciliation", Tags: []string{"Check-ins"}, Security: sec},
		func(ctx context.Context, in *struct{ Body checkinBody }) (*struct{ Body models.CheckinPreview }, error) {
			p, err := s.Service.PreviewCheckin(ctx, in.Body.Balances, in.Body.FloorChange)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body models.CheckinPreview }{Body: p}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "commit-checkin", Method: http.MethodPost, Path: "/v1/checkins", Summary: "Commit bank check-in and reconcile", Tags: []string{"Check-ins"}, Security: sec},
		func(ctx context.Context, in *struct{ Body checkinBody }) (*struct{ Body models.CheckinCommitResult }, error) {
			r, err := s.Service.CommitCheckin(ctx, in.Body.Balances, in.Body.FloorChange, in.Body.Notes)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body models.CheckinCommitResult }{Body: r}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "get-floor", Method: http.MethodGet, Path: "/v1/floor", Summary: "Current savings floor and history", Tags: []string{"Floor"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct {
			Body struct {
				CurrentFloorMinor int64                `json:"current_floor_minor"`
				History           []models.FloorChange `json:"history"`
			}
		}, error) {
			st, err := s.Store.GetSettings(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			hist, err := s.Store.ListFloorChanges(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			out := &struct {
				Body struct {
					CurrentFloorMinor int64                `json:"current_floor_minor"`
					History           []models.FloorChange `json:"history"`
				}
			}{}
			out.Body.CurrentFloorMinor = st.CurrentFloorMinor
			out.Body.History = hist
			return out, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "post-floor", Method: http.MethodPost, Path: "/v1/floor", Summary: "Record a savings floor change", Tags: []string{"Floor"}, Security: sec},
		func(ctx context.Context, in *struct{ Body models.FloorChangeInput }) (*struct{ Body models.FloorChange }, error) {
			c, err := s.Service.RecordFloorChange(ctx, in.Body)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.FloorChange }{Body: c}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "affordability-check", Method: http.MethodPost, Path: "/v1/affordability-check", Summary: "Can I buy this?", Tags: []string{"Dashboard"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				AmountMinor int64  `json:"amount_minor"`
				AccountID   string `json:"account_id,omitempty"`
			}
		}) (*struct{ Body models.Affordability }, error) {
			a, err := s.Service.Affordability(ctx, in.Body.AmountMinor)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Affordability }{Body: a}, nil
		})

	s.commitmentRoutes(sec)
	s.goalRoutes(sec)
	s.depositRoutes(sec)
	s.holdingRoutes(sec)
	s.phase2Routes(sec)

	huma.Register(s.API, huma.Operation{OperationID: "get-net-worth", Method: http.MethodGet, Path: "/v1/net-worth", Summary: "Net worth summary", Tags: []string{"Net Worth"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body models.NetWorth }, error) {
			n, err := s.Service.NetWorth(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.NetWorth }{Body: n}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "get-settings", Method: http.MethodGet, Path: "/v1/settings", Summary: "Get settings", Tags: []string{"Settings"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body models.Settings }, error) {
			st, err := s.Store.GetSettings(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Settings }{Body: st}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "patch-settings", Method: http.MethodPatch, Path: "/v1/settings", Summary: "Update payday or floor", Tags: []string{"Settings"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				PaydayDay         *int   `json:"payday_day,omitempty"`
				CurrentFloorMinor *int64 `json:"current_floor_minor,omitempty"`
			}
		}) (*struct{ Body models.Settings }, error) {
			if in.Body.CurrentFloorMinor != nil {
				if _, err := s.Service.RecordFloorChange(ctx, models.FloorChangeInput{NewAmountMinor: *in.Body.CurrentFloorMinor, Reason: "Settings update"}); err != nil {
					return nil, notFound(err)
				}
			}
			st, err := s.Store.UpdateSettings(ctx, in.Body.PaydayDay, nil)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Settings }{Body: st}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "dev-seed", Method: http.MethodPost, Path: "/v1/dev/seed", Summary: "Reset and load demo data", Tags: []string{"Dev"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct {
			Body struct {
				OK bool `json:"ok"`
			}
		}, error) {
			if !s.AllowDevSeed {
				return nil, huma.Error403Forbidden("dev seed disabled")
			}
			if err := seed.Apply(ctx, s.Store, s.Service); err != nil {
				return nil, huma.Error500InternalServerError("seed failed", err)
			}
			out := &struct {
				Body struct {
					OK bool `json:"ok"`
				}
			}{}
			out.Body.OK = true
			return out, nil
		})
}

func (s *Server) commitmentRoutes(sec []map[string][]string) {
	huma.Register(s.API, huma.Operation{OperationID: "list-commitments", Method: http.MethodGet, Path: "/v1/commitments", Summary: "List commitments", Tags: []string{"Plan"}, Security: sec},
		func(ctx context.Context, in *struct {
			Month string `query:"month"`
		}) (*struct{ Body listBody[models.Commitment] }, error) {
			month := in.Month
			if month == "" {
				month = clock.FormatMonth(clock.Today())
			}
			items, err := s.Store.ListCommitments(ctx, month)
			if err != nil {
				return nil, notFound(err)
			}
			return wrapList(items), nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "create-commitment", Method: http.MethodPost, Path: "/v1/commitments", Summary: "Create commitment", Tags: []string{"Plan"}, Security: sec},
		func(ctx context.Context, in *struct{ Body models.Commitment }) (*struct{ Body models.Commitment }, error) {
			c := in.Body
			if c.Kind == "" {
				c.Kind = models.CommitmentBill
			}
			created, err := s.Store.CreateCommitment(ctx, c)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Commitment }{Body: created}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "patch-commitment", Method: http.MethodPatch, Path: "/v1/commitments/{id}", Summary: "Update commitment", Tags: []string{"Plan"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID   string `path:"id"`
			Body struct {
				Name                  *string                `json:"name,omitempty"`
				Kind                  *models.CommitmentKind `json:"kind,omitempty"`
				AmountMinor           *int64                 `json:"amount_minor,omitempty"`
				DueDay                *int                   `json:"due_day,omitempty"`
				RemainingInstallments *int                   `json:"remaining_installments,omitempty"`
				AccountID             *string                `json:"account_id,omitempty"`
				Category              *string                `json:"category,omitempty"`
				Active                *bool                  `json:"active,omitempty"`
			}
		}) (*struct{ Body models.Commitment }, error) {
			c, err := s.Store.GetCommitment(ctx, in.ID)
			if err != nil {
				return nil, notFound(err)
			}
			if in.Body.Name != nil {
				c.Name = *in.Body.Name
			}
			if in.Body.Kind != nil {
				c.Kind = *in.Body.Kind
			}
			if in.Body.AmountMinor != nil {
				c.AmountMinor = *in.Body.AmountMinor
			}
			if in.Body.DueDay != nil {
				c.DueDay = *in.Body.DueDay
			}
			if in.Body.RemainingInstallments != nil {
				c.RemainingInstallments = in.Body.RemainingInstallments
			}
			if in.Body.AccountID != nil {
				c.AccountID = *in.Body.AccountID
			}
			if in.Body.Category != nil {
				c.Category = *in.Body.Category
			}
			if in.Body.Active != nil {
				c.Active = *in.Body.Active
			}
			c, err = s.Store.UpdateCommitment(ctx, c)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Commitment }{Body: c}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "delete-commitment", Method: http.MethodDelete, Path: "/v1/commitments/{id}", Summary: "Delete commitment", Tags: []string{"Plan"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID string `path:"id"`
		}) (*struct{}, error) {
			if err := s.Store.DeleteCommitment(ctx, in.ID); err != nil {
				return nil, notFound(err)
			}
			return nil, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "pay-commitment", Method: http.MethodPost, Path: "/v1/commitments/{id}/pay", Summary: "Mark commitment paid or unpaid for a month", Tags: []string{"Plan"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID   string `path:"id"`
			Body struct {
				Month string `json:"month,omitempty"`
				Paid  *bool  `json:"paid,omitempty"`
			}
		}) (*struct{ Body models.Commitment }, error) {
			month := in.Body.Month
			if month == "" {
				month = clock.FormatMonth(clock.Today())
			}
			paid := true
			if in.Body.Paid != nil {
				paid = *in.Body.Paid
			}
			if err := s.Store.SetCommitmentPaid(ctx, in.ID, month, paid, ""); err != nil {
				return nil, notFound(err)
			}
			c, err := s.Store.GetCommitment(ctx, in.ID)
			if err != nil {
				return nil, notFound(err)
			}
			c.PaidThisMonth = paid
			return &struct{ Body models.Commitment }{Body: c}, nil
		})
}

func (s *Server) goalRoutes(sec []map[string][]string) {
	huma.Register(s.API, huma.Operation{OperationID: "list-goals", Method: http.MethodGet, Path: "/v1/savings-goals", Summary: "List savings goals", Tags: []string{"Savings"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body listBody[models.SavingsGoal] }, error) {
			items, err := s.Store.ListSavingsGoals(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			return wrapList(items), nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "create-goal", Method: http.MethodPost, Path: "/v1/savings-goals", Summary: "Create savings goal", Tags: []string{"Savings"}, Security: sec},
		func(ctx context.Context, in *struct{ Body models.SavingsGoal }) (*struct{ Body models.SavingsGoal }, error) {
			g, err := s.Store.CreateSavingsGoal(ctx, in.Body)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.SavingsGoal }{Body: g}, nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "patch-goal", Method: http.MethodPatch, Path: "/v1/savings-goals/{id}", Summary: "Update savings goal", Tags: []string{"Savings"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID   string `path:"id"`
			Body struct {
				Name                     *string `json:"name,omitempty"`
				TargetAmountMinor        *int64  `json:"target_amount_minor,omitempty"`
				CurrentSavedMinor        *int64  `json:"current_saved_minor,omitempty"`
				TargetDate               *string `json:"target_date,omitempty"`
				MonthlyContributionMinor *int64  `json:"monthly_contribution_minor,omitempty"`
			}
		}) (*struct{ Body models.SavingsGoal }, error) {
			g, err := s.Store.GetSavingsGoal(ctx, in.ID)
			if err != nil {
				return nil, notFound(err)
			}
			if in.Body.Name != nil {
				g.Name = *in.Body.Name
			}
			if in.Body.TargetAmountMinor != nil {
				g.TargetAmountMinor = *in.Body.TargetAmountMinor
			}
			if in.Body.CurrentSavedMinor != nil {
				g.CurrentSavedMinor = *in.Body.CurrentSavedMinor
			}
			if in.Body.TargetDate != nil {
				g.TargetDate = *in.Body.TargetDate
			}
			if in.Body.MonthlyContributionMinor != nil {
				g.MonthlyContributionMinor = *in.Body.MonthlyContributionMinor
			}
			g, err = s.Store.UpdateSavingsGoal(ctx, g)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.SavingsGoal }{Body: g}, nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "delete-goal", Method: http.MethodDelete, Path: "/v1/savings-goals/{id}", Summary: "Delete savings goal", Tags: []string{"Savings"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID string `path:"id"`
		}) (*struct{}, error) {
			if err := s.Store.DeleteSavingsGoal(ctx, in.ID); err != nil {
				return nil, notFound(err)
			}
			return nil, nil
		})
}

func (s *Server) depositRoutes(sec []map[string][]string) {
	huma.Register(s.API, huma.Operation{OperationID: "list-deposits", Method: http.MethodGet, Path: "/v1/deposits", Summary: "List FDs and RDs", Tags: []string{"Deposits"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body listBody[models.Deposit] }, error) {
			items, err := s.Service.ListDeposits(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			return wrapList(items), nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "create-deposit", Method: http.MethodPost, Path: "/v1/deposits", Summary: "Create FD or RD", Tags: []string{"Deposits"}, Security: sec},
		func(ctx context.Context, in *struct{ Body models.Deposit }) (*struct{ Body models.Deposit }, error) {
			d, err := s.Store.CreateDeposit(ctx, in.Body)
			if err != nil {
				return nil, notFound(err)
			}
			d, err = s.Service.GetDeposit(ctx, d.ID)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Deposit }{Body: d}, nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "patch-deposit", Method: http.MethodPatch, Path: "/v1/deposits/{id}", Summary: "Update FD or RD", Tags: []string{"Deposits"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID   string `path:"id"`
			Body struct {
				Institution             *string             `json:"institution,omitempty"`
				Type                    *models.DepositType `json:"type,omitempty"`
				PrincipalMinor          *int64              `json:"principal_minor,omitempty"`
				MonthlyInstallmentMinor *int64              `json:"monthly_installment_minor,omitempty"`
				AnnualRateBps           *int                `json:"annual_rate_bps,omitempty"`
				CompoundingPerYear      *int                `json:"compounding_per_year,omitempty"`
				StartDate               *string             `json:"start_date,omitempty"`
				MaturityDate            *string             `json:"maturity_date,omitempty"`
				Currency                *string             `json:"currency,omitempty"`
			}
		}) (*struct{ Body models.Deposit }, error) {
			d, err := s.Store.GetDeposit(ctx, in.ID)
			if err != nil {
				return nil, notFound(err)
			}
			if in.Body.Institution != nil {
				d.Institution = *in.Body.Institution
			}
			if in.Body.Type != nil {
				d.Type = *in.Body.Type
			}
			if in.Body.PrincipalMinor != nil {
				d.PrincipalMinor = *in.Body.PrincipalMinor
			}
			if in.Body.MonthlyInstallmentMinor != nil {
				d.MonthlyInstallmentMinor = *in.Body.MonthlyInstallmentMinor
			}
			if in.Body.AnnualRateBps != nil {
				d.AnnualRateBps = *in.Body.AnnualRateBps
			}
			if in.Body.CompoundingPerYear != nil {
				d.CompoundingPerYear = *in.Body.CompoundingPerYear
			}
			if in.Body.StartDate != nil {
				d.StartDate = *in.Body.StartDate
			}
			if in.Body.MaturityDate != nil {
				d.MaturityDate = *in.Body.MaturityDate
			}
			if in.Body.Currency != nil {
				d.Currency = *in.Body.Currency
			}
			if _, err := s.Store.UpdateDeposit(ctx, d); err != nil {
				return nil, notFound(err)
			}
			d, err = s.Service.GetDeposit(ctx, in.ID)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Deposit }{Body: d}, nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "delete-deposit", Method: http.MethodDelete, Path: "/v1/deposits/{id}", Summary: "Delete deposit", Tags: []string{"Deposits"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID string `path:"id"`
		}) (*struct{}, error) {
			if err := s.Store.DeleteDeposit(ctx, in.ID); err != nil {
				return nil, notFound(err)
			}
			return nil, nil
		})
}

func (s *Server) holdingRoutes(sec []map[string][]string) {
	huma.Register(s.API, huma.Operation{OperationID: "list-holdings", Method: http.MethodGet, Path: "/v1/holdings", Summary: "List holdings", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body listBody[models.Holding] }, error) {
			items, err := s.Service.ListHoldings(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			return wrapList(items), nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "create-holding", Method: http.MethodPost, Path: "/v1/holdings", Summary: "Create holding", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, in *struct{ Body models.Holding }) (*struct{ Body models.Holding }, error) {
			h, err := s.Store.CreateHolding(ctx, in.Body)
			if err != nil {
				return nil, notFound(err)
			}
			h, err = s.Service.GetHolding(ctx, h.ID)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Holding }{Body: h}, nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "patch-holding", Method: http.MethodPatch, Path: "/v1/holdings/{id}", Summary: "Update holding", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID   string `path:"id"`
			Body struct {
				Broker           *string  `json:"broker,omitempty"`
				Symbol           *string  `json:"symbol,omitempty"`
				Market           *string  `json:"market,omitempty"`
				Quantity         *float64 `json:"quantity,omitempty"`
				AvgBuyPriceMinor *int64   `json:"avg_buy_price_minor,omitempty"`
				Currency         *string  `json:"currency,omitempty"`
				LatestPriceMinor *int64   `json:"latest_price_minor,omitempty"`
			}
		}) (*struct{ Body models.Holding }, error) {
			h, err := s.Store.GetHolding(ctx, in.ID)
			if err != nil {
				return nil, notFound(err)
			}
			if in.Body.Broker != nil {
				h.Broker = *in.Body.Broker
			}
			if in.Body.Symbol != nil {
				h.Symbol = *in.Body.Symbol
			}
			if in.Body.Market != nil {
				h.Market = *in.Body.Market
			}
			if in.Body.Quantity != nil {
				h.Quantity = *in.Body.Quantity
			}
			if in.Body.AvgBuyPriceMinor != nil {
				h.AvgBuyPriceMinor = *in.Body.AvgBuyPriceMinor
			}
			if in.Body.Currency != nil {
				h.Currency = *in.Body.Currency
			}
			if in.Body.LatestPriceMinor != nil {
				h.LatestPriceMinor = in.Body.LatestPriceMinor
			}
			if _, err := s.Store.UpdateHolding(ctx, h); err != nil {
				return nil, notFound(err)
			}
			h, err = s.Service.GetHolding(ctx, in.ID)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Holding }{Body: h}, nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "delete-holding", Method: http.MethodDelete, Path: "/v1/holdings/{id}", Summary: "Delete holding", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID string `path:"id"`
		}) (*struct{}, error) {
			if err := s.Store.DeleteHolding(ctx, in.ID); err != nil {
				return nil, notFound(err)
			}
			return nil, nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "get-fx", Method: http.MethodGet, Path: "/v1/fx-rates", Summary: "Get USD/INR rate", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body models.FXRate }, error) {
			r, err := s.Store.GetFXRate(ctx, "USDINR")
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.FXRate }{Body: r}, nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "put-fx", Method: http.MethodPut, Path: "/v1/fx-rates", Summary: "Update USD/INR rate", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, in *struct{ Body models.FXRate }) (*struct{ Body models.FXRate }, error) {
			r := in.Body
			if strings.TrimSpace(r.Pair) == "" {
				r.Pair = "USDINR"
			}
			saved, err := s.Store.PutFXRate(ctx, r)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.FXRate }{Body: saved}, nil
		})
}
