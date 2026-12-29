package api

import (
	"context"
	"net/http"

	"finz/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Server) transactionRoutes(sec []map[string][]string) {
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
				ClientID    string         `json:"client_id,omitempty"`
			}
		}) (*struct{ Body models.Transaction }, error) {
			t, err := s.Service.ApplyTransaction(ctx, models.Transaction{
				AccountID: in.Body.AccountID, AmountMinor: in.Body.AmountMinor, Type: in.Body.Type, Category: in.Body.Category, Note: in.Body.Note, OccurredOn: in.Body.OccurredOn, ClientID: in.Body.ClientID,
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
}
