package api

import (
	"context"
	"net/http"
	"strings"

	"finz/internal/models"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Server) holdingRoutes(sec []map[string][]string) {
	huma.Register(s.API, huma.Operation{OperationID: "list-holdings", Method: http.MethodGet, Path: "/v1/holdings", Summary: "List holdings", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body listBody[models.Holding] }, error) {
			items, err := s.Service.ListHoldings(ctx)
			if err != nil {
				return nil, notFound(err)
			}
			return wrapList(items), nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "create-holding", Method: http.MethodPost, Path: "/v1/holdings", Summary: "Create holding", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, in *struct{ Body models.Holding }) (*struct{ Body models.Holding }, error) {
			h, err := s.Store.CreateHolding(ctx, in.Body)
			if err != nil {
				return nil, notFound(err)
			}
			h, err = s.Service.GetHolding(ctx, h.ID)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Holding }{Body: h}, nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "patch-holding", Method: http.MethodPatch, Path: "/v1/holdings/{id}", Summary: "Update holding", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID   string `path:"id"`
			Body struct {
				Broker           *string  `json:"broker,omitempty"`
				Symbol           *string  `json:"symbol,omitempty"`
				Market           *string  `json:"market,omitempty"`
				Quantity         *float64 `json:"quantity,omitempty"`
				AvgBuyPriceMinor *int64   `json:"avg_buy_price_minor,omitempty"`
				Currency         *string  `json:"currency,omitempty"`
				LatestPriceMinor *int64   `json:"latest_price_minor,omitempty"`
			}
		}) (*struct{ Body models.Holding }, error) {
			h, err := s.Store.GetHolding(ctx, in.ID)
			if err != nil {
				return nil, notFound(err)
			}
			if in.Body.Broker != nil {
				h.Broker = *in.Body.Broker
			}
			if in.Body.Symbol != nil {
				h.Symbol = *in.Body.Symbol
			}
			if in.Body.Market != nil {
				h.Market = *in.Body.Market
			}
			if in.Body.Quantity != nil {
				h.Quantity = *in.Body.Quantity
			}
			if in.Body.AvgBuyPriceMinor != nil {
				h.AvgBuyPriceMinor = *in.Body.AvgBuyPriceMinor
			}
			if in.Body.Currency != nil {
				h.Currency = *in.Body.Currency
			}
			if in.Body.LatestPriceMinor != nil {
				h.LatestPriceMinor = in.Body.LatestPriceMinor
			}
			if _, err := s.Store.UpdateHolding(ctx, h); err != nil {
				return nil, notFound(err)
			}
			h, err = s.Service.GetHolding(ctx, in.ID)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.Holding }{Body: h}, nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "delete-holding", Method: http.MethodDelete, Path: "/v1/holdings/{id}", Summary: "Delete holding", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, in *struct {
			ID string `path:"id"`
		}) (*struct{}, error) {
			if err := s.Store.DeleteHolding(ctx, in.ID); err != nil {
				return nil, notFound(err)
			}
			return nil, nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "get-fx", Method: http.MethodGet, Path: "/v1/fx-rates", Summary: "Get USD/INR rate", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, _ *struct{}) (*struct{ Body models.FXRate }, error) {
			r, err := s.Store.GetFXRate(ctx, "USDINR")
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.FXRate }{Body: r}, nil
		})
	huma.Register(s.API, huma.Operation{OperationID: "put-fx", Method: http.MethodPut, Path: "/v1/fx-rates", Summary: "Update USD/INR rate", Tags: []string{"Holdings"}, Security: sec},
		func(ctx context.Context, in *struct{ Body models.FXRate }) (*struct{ Body models.FXRate }, error) {
			r := in.Body
			if strings.TrimSpace(r.Pair) == "" {
				r.Pair = "USDINR"
			}
			saved, err := s.Store.PutFXRate(ctx, r)
			if err != nil {
				return nil, notFound(err)
			}
			return &struct{ Body models.FXRate }{Body: saved}, nil
		})
}
