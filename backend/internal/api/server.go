package api

import (
	"context"
	"net/http"

	"finz/internal/domain"
	"finz/internal/httpserver"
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
	r.Use(middleware.Recoverer)
	r.Use(httpserver.LimitBody(2 << 20))
	r.Use(httpserver.AccessLog(httpserver.NewLogger()))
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
	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := st.Ping(req.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"ok":false,"service":"finz","detail":"database unavailable"}`))
			return
		}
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
	if store.IsNotFound(err) {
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

	s.accountRoutes(sec)
	s.transactionRoutes(sec)
	s.checkinRoutes(sec)
	s.floorRoutes(sec)
	s.affordabilityRoutes(sec)
	s.commitmentRoutes(sec)
	s.goalRoutes(sec)
	s.depositRoutes(sec)
	s.holdingRoutes(sec)
	s.brokerRoutes(sec)
	s.marketRoutes(sec)
	s.importRoutes(sec)
	s.portfolioRoutes(sec)
	s.netWorthRoutes(sec)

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
