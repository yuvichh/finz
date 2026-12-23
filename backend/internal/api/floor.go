package api

import (
	"context"
	"net/http"

	"finz/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Server) floorRoutes(sec []map[string][]string) {
	huma.Register(s.API, huma.Operation{OperationID: "get-floor", Method: http.MethodGet, Path: "/v1/floor", Summary: "Current savings floor and history", Tags: []string{"Floor"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct {
			Body struct {
				CurrentFloorMinor int64                `json:"current_floor_minor"`
				History           []models.FloorChange `json:"history"`
			}
		}, error) {
			st, err := s.Store.GetSettings(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			hist, err := s.Store.ListFloorChanges(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			out := &struct {
				Body struct {
					CurrentFloorMinor int64                `json:"current_floor_minor"`
					History           []models.FloorChange `json:"history"`
				}
			}{}
			out.Body.CurrentFloorMinor = st.CurrentFloorMinor
			out.Body.History = hist
			return out, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "post-floor", Method: http.MethodPost, Path: "/v1/floor", Summary: "Record a savings floor change", Tags: []string{"Floor"}, Security: sec},
		func(ctx context.Context, in *struct{ Body models.FloorChangeInput }) (*struct{ Body models.FloorChange }, error) {
			c, err := s.Service.RecordFloorChange(ctx, in.Body)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.FloorChange }{Body: c}, nil
		})
}
