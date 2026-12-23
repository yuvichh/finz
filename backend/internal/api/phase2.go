package api

import (
	"context"
	"io"
	"net/http"
	"strings"

	"finz/internal/brokers"
	"finz/internal/brokers/indmoney"
	"finz/internal/brokers/vested"
	"finz/internal/brokers/zerodha"
	"finz/internal/imports"
	"finz/internal/market"
	"finz/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Server) phase2Routes(sec []map[string][]string) {
	huma.Register(s.API, huma.Operation{OperationID: "broker-status", Method: http.MethodGet, Path: "/v1/brokers", Summary: "Broker connection status (no secrets)", Tags: []string{"Brokers"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct {
			Body struct {
				Zerodha  zerodha.ZerodhaStatus   `json:"zerodha"`
				Indmoney indmoney.IndmoneyStatus `json:"indmoney"`
			}
		}, error) {
			out := &struct {
				Body struct {
					Zerodha  zerodha.ZerodhaStatus   `json:"zerodha"`
					Indmoney indmoney.IndmoneyStatus `json:"indmoney"`
				}
			}{}
			out.Body.Zerodha = zerodha.GetStatus(ctx, s.Store)
			out.Body.Indmoney = indmoney.GetStatus(ctx, s.Store)
			return out, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "zerodha-credentials", Method: http.MethodPut, Path: "/v1/brokers/zerodha/credentials", Summary: "Store Zerodha Kite API key and secret", Tags: []string{"Brokers"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				APIKey    string `json:"api_key"`
				APISecret string `json:"api_secret"`
			}
		}) (*struct{ Body zerodha.ZerodhaStatus }, error) {
			if err := zerodha.SaveCredentials(ctx, s.Store, in.Body.APIKey, in.Body.APISecret); err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body zerodha.ZerodhaStatus }{Body: zerodha.GetStatus(ctx, s.Store)}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "zerodha-login-url", Method: http.MethodGet, Path: "/v1/brokers/zerodha/login-url", Summary: "Kite Connect Personal login URL", Tags: []string{"Brokers"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct {
			Body struct {
				LoginURL string `json:"login_url"`
			}
		}, error) {
			u, err := zerodha.LoginURLForStore(ctx, s.Store)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			out := &struct {
				Body struct {
					LoginURL string `json:"login_url"`
				}
			}{}
			out.Body.LoginURL = u
			return out, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "zerodha-callback", Method: http.MethodPost, Path: "/v1/brokers/zerodha/callback", Summary: "Exchange Kite request token or store daily access token", Tags: []string{"Brokers"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				RequestToken string `json:"request_token,omitempty"`
				AccessToken  string `json:"access_token,omitempty"`
			}
		}) (*struct{ Body zerodha.ZerodhaStatus }, error) {
			if err := zerodha.ExchangeAndStore(ctx, s.Store, in.Body.RequestToken, in.Body.AccessToken); err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body zerodha.ZerodhaStatus }{Body: zerodha.GetStatus(ctx, s.Store)}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "zerodha-sync", Method: http.MethodPost, Path: "/v1/brokers/zerodha/sync", Summary: "Sync Zerodha holdings, positions, and margins", Tags: []string{"Brokers"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body brokers.SyncResult }, error) {
			r, err := zerodha.Sync(ctx, s.Store)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body brokers.SyncResult }{Body: r}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "indmoney-credentials", Method: http.MethodPut, Path: "/v1/brokers/indmoney/credentials", Summary: "Store INDmoney access token", Tags: []string{"Brokers"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				AccessToken string `json:"access_token"`
			}
		}) (*struct{ Body indmoney.IndmoneyStatus }, error) {
			if err := indmoney.SaveToken(ctx, s.Store, in.Body.AccessToken); err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body indmoney.IndmoneyStatus }{Body: indmoney.GetStatus(ctx, s.Store)}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "indmoney-sync", Method: http.MethodPost, Path: "/v1/brokers/indmoney/sync", Summary: "Sync INDmoney Indian and US holdings", Tags: []string{"Brokers"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body brokers.SyncResult }, error) {
			r, err := indmoney.Sync(ctx, s.Store)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body brokers.SyncResult }{Body: r}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "vested-import", Method: http.MethodPost, Path: "/v1/brokers/vested/import", Summary: "Preview or upsert Vested holdings CSV", Tags: []string{"Brokers"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				CSV    string `json:"csv"`
				Commit bool   `json:"commit,omitempty"`
			}
		}) (*struct {
			Body struct {
				Preview vested.Preview     `json:"preview"`
				Result  brokers.SyncResult `json:"result"`
			}
		}, error) {
			preview, err := vested.Parse(strings.NewReader(in.Body.CSV))
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			result, err := vested.Import(ctx, s.Store, preview, in.Body.Commit)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			out := &struct {
				Body struct {
					Preview vested.Preview     `json:"preview"`
					Result  brokers.SyncResult `json:"result"`
				}
			}{}
			out.Body.Preview = preview
			out.Body.Result = result
			return out, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "market-refresh", Method: http.MethodPost, Path: "/v1/market/refresh", Summary: "Refresh stock quotes and USD/INR FX", Tags: []string{"Market"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body market.RefreshResult }, error) {
			r, err := s.Market.Refresh(ctx)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body market.RefreshResult }{Body: r}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "csv-preview", Method: http.MethodPost, Path: "/v1/imports/csv/preview", Summary: "Preview Spendee/Flow/bank CSV import", Tags: []string{"Imports"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				CSV       string `json:"csv"`
				AccountID string `json:"account_id,omitempty"`
			}
		}) (*struct{ Body imports.CSVPreview }, error) {
			p, err := imports.PreviewCSV(ctx, s.Store, in.Body.CSV, in.Body.AccountID)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body imports.CSVPreview }{Body: p}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "csv-commit", Method: http.MethodPost, Path: "/v1/imports/csv/commit", Summary: "Commit CSV import with SHA-256 dedupe", Tags: []string{"Imports"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				CSV       string `json:"csv"`
				AccountID string `json:"account_id,omitempty"`
			}
		}) (*struct{ Body imports.CSVCommitResult }, error) {
			r, err := imports.CommitCSV(ctx, s.Store, s.Service, in.Body.CSV, in.Body.AccountID)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body imports.CSVCommitResult }{Body: r}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "email-alert", Method: http.MethodPost, Path: "/v1/imports/email-alert", Summary: "Parse a bank/UPI/card alert email", Tags: []string{"Imports"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				Text      string `json:"text"`
				AccountID string `json:"account_id,omitempty"`
				Commit    bool   `json:"commit,omitempty"`
			}
		}) (*struct{ Body imports.AlertResult }, error) {
			r, err := imports.HandleAlert(ctx, s.Store, s.Service, in.Body.Text, in.Body.AccountID, in.Body.Commit)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body imports.AlertResult }{Body: r}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "portfolio-breakdown", Method: http.MethodGet, Path: "/v1/portfolio/breakdown", Summary: "Holdings by broker, IN vs US, P&L", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body models.PortfolioBreakdown }, error) {
			b, err := s.Service.PortfolioBreakdown(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.PortfolioBreakdown }{Body: b}, nil
		})
}

// keep io imported if raw CSV uploads are added later
var _ = io.EOF
