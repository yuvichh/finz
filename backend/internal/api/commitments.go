package api

import (
	"context"
	"net/http"

	"finz/internal/clock"
	"finz/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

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
