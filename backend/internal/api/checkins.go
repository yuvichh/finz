package api

import (
	"context"
	"net/http"

	"finz/internal/domain"
	"finz/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Server) checkinRoutes(sec []map[string][]string) {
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
}
