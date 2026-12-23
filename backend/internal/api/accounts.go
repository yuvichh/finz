package api

import (
	"context"
	"net/http"

	"finz/internal/domain"
	"finz/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Server) accountRoutes(sec []map[string][]string) {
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
}
