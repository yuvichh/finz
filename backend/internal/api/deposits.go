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
