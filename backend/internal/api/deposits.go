package api

import (
	"context"
	"net/http"

	"finz/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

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
		func(ctx context.Context, in *struct {
			Body struct {
				Institution             string             `json:"institution"`
				Type                    models.DepositType `json:"type"`
				PrincipalMinor          int64              `json:"principal_minor,omitempty"`
				MonthlyInstallmentMinor int64              `json:"monthly_installment_minor,omitempty"`
				AnnualRateBps           int                `json:"annual_rate_bps"`
				CompoundingPerYear      int                `json:"compounding_per_year,omitempty"`
				StartDate               string             `json:"start_date"`
				MaturityDate            string             `json:"maturity_date"`
				Currency                string             `json:"currency,omitempty"`
			}
		}) (*struct{ Body models.Deposit }, error) {
			d, err := s.Store.CreateDeposit(ctx, models.Deposit{
				Institution: in.Body.Institution, Type: in.Body.Type, PrincipalMinor: in.Body.PrincipalMinor,
				MonthlyInstallmentMinor: in.Body.MonthlyInstallmentMinor, AnnualRateBps: in.Body.AnnualRateBps,
				CompoundingPerYear: in.Body.CompoundingPerYear, StartDate: in.Body.StartDate, MaturityDate: in.Body.MaturityDate,
				Currency: in.Body.Currency,
			})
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
	huma.Register(s.API, huma.Operation{OperationID: "close-deposit", Method: http.MethodPost, Path: "/v1/deposits/{id}/close", Summary: "Close an FD or RD", Tags: []string{"Deposits"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID   string `path:"id"`
			Body struct {
				ClosedOn         string `json:"closed_on,omitempty"`
				ClosedValueMinor *int64 `json:"closed_value_minor,omitempty"`
				CreditAccountID  string `json:"credit_account_id,omitempty"`
			}
		}) (*struct{ Body models.Deposit }, error) {
			d, err := s.Service.CloseDeposit(ctx, in.ID, in.Body.ClosedOn, in.Body.ClosedValueMinor, in.Body.CreditAccountID)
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
