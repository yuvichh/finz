package api

import (
	"context"
	"net/http"

	"finz/internal/market"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Server) marketRoutes(sec []map[string][]string) {
	huma.Register(s.API, huma.Operation{OperationID: "market-refresh", Method: http.MethodPost, Path: "/v1/market/refresh", Summary: "Refresh stock quotes and USD/INR FX", Tags: []string{"Market"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body market.RefreshResult }, error) {
			r, err := s.Market.Refresh(ctx)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body market.RefreshResult }{Body: r}, nil
		})
}
