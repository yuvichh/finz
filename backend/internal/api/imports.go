package api

import (
	"context"
	"net/http"

	"finz/internal/imports"

	"github.com/danielgtaylor/huma/v2"
)

func (s *Server) importRoutes(sec []map[string][]string) {
	huma.Register(s.API, huma.Operation{OperationID: "csv-preview", Method: http.MethodPost, Path: "/v1/imports/csv/preview", Summary: "Preview Spendee/Flow/bank CSV import", Tags: []string{"Imports"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				CSV       string `json:"csv"`
				AccountID string `json:"account_id,omitempty"`
			}
		}) (*struct{ Body imports.CSVPreview }, error) {
			p, err := imports.PreviewCSV(ctx, s.Store, in.Body.CSV, in.Body.AccountID)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body imports.CSVPreview }{Body: p}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "csv-commit", Method: http.MethodPost, Path: "/v1/imports/csv/commit", Summary: "Commit CSV import with SHA-256 dedupe", Tags: []string{"Imports"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				CSV       string `json:"csv"`
				AccountID string `json:"account_id,omitempty"`
			}
		}) (*struct{ Body imports.CSVCommitResult }, error) {
			r, err := imports.CommitCSV(ctx, s.Store, s.Service, in.Body.CSV, in.Body.AccountID)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body imports.CSVCommitResult }{Body: r}, nil
		})

	huma.Register(s.API, huma.Operation{OperationID: "email-alert", Method: http.MethodPost, Path: "/v1/imports/email-alert", Summary: "Parse a bank/UPI/card alert email", Tags: []string{"Imports"}, Security: sec},
		func(ctx context.Context, in *struct {
			Body struct {
				Text      string `json:"text"`
				AccountID string `json:"account_id,omitempty"`
				Commit    bool   `json:"commit,omitempty"`
			}
		}) (*struct{ Body imports.AlertResult }, error) {
			r, err := imports.HandleAlert(ctx, s.Store, s.Service, in.Body.Text, in.Body.AccountID, in.Body.Commit)
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
			return &struct{ Body imports.AlertResult }{Body: r}, nil
		})
}
