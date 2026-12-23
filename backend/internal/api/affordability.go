package api

import (
	"context"
	"net/http"

	"finz/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Server) affordabilityRoutes(sec []map[string][]string) {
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
}
