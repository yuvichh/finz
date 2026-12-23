package vested

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"finz/internal/brokers"
	"finz/internal/models"
	"finz/internal/store"
)

type Row struct {
	Symbol           string  `json:"symbol"`
	Quantity         float64 `json:"quantity"`
	AveragePriceUSD  float64 `json:"average_price_usd"`
	AvgBuyPriceMinor int64   `json:"avg_buy_price_minor"`
}

type Preview struct {
	Rows    []Row `json:"rows"`
	Count   int   `json:"count"`
	Skipped int   `json:"skipped"`
}

func Parse(r io.Reader) (Preview, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1
	records, err := cr.ReadAll()
	if err != nil {
		return Preview{}, err
	}
	if len(records) == 0 {
		return Preview{}, fmt.Errorf("empty csv")
	}
	header := normalizeHeader(records[0])
	symIdx := findCol(header, "symbol", "ticker", "stock", "instrument")
	qtyIdx := findCol(header, "quantity", "qty", "shares", "units")
	pxIdx := findCol(header, "average price", "avg price", "average_price", "avg_price", "avg cost", "average cost", "cost basis", "avgcost")
	if symIdx < 0 || qtyIdx < 0 || pxIdx < 0 {
		return Preview{}, fmt.Errorf("vested csv needs symbol, quantity, and average price columns")
	}
	out := Preview{Rows: []Row{}}
	for _, rec := range records[1:] {
		if len(rec) <= max(symIdx, qtyIdx, pxIdx) {
			out.Skipped++
			continue
		}
		sym := strings.ToUpper(strings.TrimSpace(rec[symIdx]))
		qty, err1 := parseFloat(rec[qtyIdx])
		px, err2 := parseFloat(rec[pxIdx])
		if sym == "" || err1 != nil || err2 != nil || qty == 0 {
			out.Skipped++
			continue
		}
		out.Rows = append(out.Rows, Row{
			Symbol: sym, Quantity: qty, AveragePriceUSD: px, AvgBuyPriceMinor: int64(math.Round(px * 100)),
		})
	}
	out.Count = len(out.Rows)
	return out, nil
}

func Import(ctx context.Context, st store.Store, preview Preview, commit bool) (brokers.SyncResult, error) {
	result := brokers.SyncResult{Broker: "vested", Holdings: []models.Holding{}, Currency: "USD"}
	if !commit {
		for _, row := range preview.Rows {
			result.Holdings = append(result.Holdings, models.Holding{
				Broker: "vested", Symbol: row.Symbol, Market: "US", Quantity: row.Quantity,
				AvgBuyPriceMinor: row.AvgBuyPriceMinor, Currency: "USD",
			})
		}
		result.HoldingsUpserted = len(preview.Rows)
		return result, nil
	}
	for _, row := range preview.Rows {
		saved, err := brokers.UpsertHolding(ctx, st, models.Holding{
			Broker: "vested", Symbol: row.Symbol, Market: "US", Quantity: row.Quantity,
			AvgBuyPriceMinor: row.AvgBuyPriceMinor, Currency: "USD",
		})
		if err != nil {
			return result, err
		}
		result.Holdings = append(result.Holdings, saved)
		result.HoldingsUpserted++
	}
	if _, err := brokers.EnsureBrokerageAccount(ctx, st, "Vested", "Vested", "USD", 0); err != nil {
		return result, err
	}
	return result, nil
}

func normalizeHeader(cols []string) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		s := strings.ToLower(strings.TrimSpace(c))
		s = strings.ReplaceAll(s, "_", " ")
		s = strings.ReplaceAll(s, "-", " ")
		out[i] = s
	}
	return out
}

func findCol(header []string, names ...string) int {
	for i, h := range header {
		for _, n := range names {
			if h == n || strings.Contains(h, n) {
				return i
			}
		}
	}
	return -1
}

func parseFloat(s string) (float64, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", "")
	s = strings.TrimPrefix(s, "$")
	s = strings.TrimPrefix(s, "USD")
	s = strings.TrimSpace(s)
	return strconv.ParseFloat(s, 64)
}

func max(a, b, c int) int {
	m := a
	if b > m {
		m = b
	}
	if c > m {
		m = c
	}
	return m
}
