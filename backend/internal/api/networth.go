package api

import (
	"context"
	"net/http"

	"finz/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Server) netWorthRoutes(sec []map[string][]string) {
	huma.Register(s.API, huma.Operation{OperationID: "get-net-worth", Method: http.MethodGet, Path: "/v1/net-worth", Summary: "Net worth summary", Tags: []string{"Net Worth"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body models.NetWorth }, error) {
			n, err := s.Service.NetWorth(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.NetWorth }{Body: n}, nil
		})
}
