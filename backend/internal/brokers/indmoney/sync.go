package indmoney

import (
	"context"
	"fmt"
	"math"
	"strings"

	"finz/internal/brokers"
	"finz/internal/models"
	"finz/internal/money"
	"finz/internal/store"
)

const secretToken = "indmoney.access_token"

type IndmoneyStatus struct {
	Configured bool `json:"configured"`
	HasToken   bool `json:"has_token"`
}

func SaveToken(ctx context.Context, st store.Store, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return fmt.Errorf("access_token is required")
	}
	return st.PutSecret(ctx, secretToken, []byte(token))
}

func LoadToken(ctx context.Context, st store.Store) (string, error) {
	b, err := st.GetSecret(ctx, secretToken)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func GetStatus(ctx context.Context, st store.Store) IndmoneyStatus {
	ok, _ := st.HasSecret(ctx, secretToken)
	return IndmoneyStatus{Configured: ok, HasToken: ok}
}

func Sync(ctx context.Context, st store.Store) (brokers.SyncResult, error) {
	result := brokers.SyncResult{Broker: "indmoney", Holdings: []models.Holding{}}
	token, err := LoadToken(ctx, st)
	if err != nil || strings.TrimSpace(token) == "" {
		return result, brokers.MissingCreds("indmoney")
	}
	client := NewClient()
	in, err := client.IndianHoldings(ctx, token)
	if err != nil {
		return result, err
	}
	us, err := client.USHoldings(ctx, token)
	if err != nil {
		return result, err
	}
	for _, h := range in {
		if h.TotalQty == 0 || h.Symbol == "" {
			continue
		}
		saved, err := brokers.UpsertHolding(ctx, st, models.Holding{
			Broker: "indmoney", Symbol: h.Symbol, Market: "IN", Quantity: h.TotalQty,
			AvgBuyPriceMinor: money.RoundINR(h.AvgPrice), Currency: "INR",
		})
		if err != nil {
			return result, err
		}
		result.Holdings = append(result.Holdings, saved)
		result.HoldingsUpserted++
	}
	for _, h := range us {
		if h.Quantity == 0 || h.Symbol == "" {
			continue
		}
		saved, err := brokers.UpsertHolding(ctx, st, models.Holding{
			Broker: "indmoney", Symbol: h.Symbol, Market: "US", Quantity: h.Quantity,
			AvgBuyPriceMinor: usdCents(h.AvgPrice), Currency: "USD",
		})
		if err != nil {
			return result, err
		}
		result.Holdings = append(result.Holdings, saved)
		result.HoldingsUpserted++
	}
	if _, err := brokers.EnsureBrokerageAccount(ctx, st, "INDmoney", "INDmoney", "INR", 0); err != nil {
		return result, err
	}
	return result, nil
}

func usdCents(v float64) int64 {
	return int64(math.Round(v * 100))
}
