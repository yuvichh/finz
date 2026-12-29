package api

import (
	"context"
	"net/http"

	"finz/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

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
		func(ctx context.Context, in *struct {
			Body struct {
				Name                     string `json:"name"`
				TargetAmountMinor        int64  `json:"target_amount_minor"`
				CurrentSavedMinor        int64  `json:"current_saved_minor,omitempty"`
				TargetDate               string `json:"target_date,omitempty"`
				MonthlyContributionMinor int64  `json:"monthly_contribution_minor,omitempty"`
			}
		}) (*struct{ Body models.SavingsGoal }, error) {
			g, err := s.Store.CreateSavingsGoal(ctx, models.SavingsGoal{
				Name: in.Body.Name, TargetAmountMinor: in.Body.TargetAmountMinor, CurrentSavedMinor: in.Body.CurrentSavedMinor,
				TargetDate: in.Body.TargetDate, MonthlyContributionMinor: in.Body.MonthlyContributionMinor,
			})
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
	huma.Register(s.API, huma.Operation{OperationID: "contribute-goal", Method: http.MethodPost, Path: "/v1/savings-goals/{id}/contribute", Summary: "Add a contribution to a savings goal", Tags: []string{"Savings"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID   string `path:"id"`
			Body struct {
				AmountMinor int64 `json:"amount_minor"`
			}
		}) (*struct{ Body models.SavingsGoal }, error) {
			g, err := s.Service.ContributeGoal(ctx, in.ID, in.Body.AmountMinor)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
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
