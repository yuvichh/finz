package api

import (
	"context"
	"net/http"

	"finz/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Server) portfolioRoutes(sec []map[string][]string) {
	huma.Register(s.API, huma.Operation{OperationID: "portfolio-breakdown", Method: http.MethodGet, Path: "/v1/portfolio/breakdown", Summary: "Holdings by broker, IN vs US, P&L", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body models.PortfolioBreakdown }, error) {
			b, err := s.Service.PortfolioBreakdown(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.PortfolioBreakdown }{Body: b}, nil
		})
}
