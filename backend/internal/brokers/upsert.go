package brokers

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"finz/internal/models"
	"finz/internal/store"
)

type SyncResult struct {
	Broker          string           `json:"broker"`
	HoldingsUpserted int             `json:"holdings_upserted"`
	PositionsSeen   int              `json:"positions_seen"`
	CashMinor       *int64           `json:"cash_minor,omitempty"`
	Currency        string           `json:"currency,omitempty"`
	Holdings        []models.Holding `json:"holdings"`
}

func UpsertHolding(ctx context.Context, st store.Store, h models.Holding) (models.Holding, error) {
	h.Broker = strings.ToLower(strings.TrimSpace(h.Broker))
	h.Symbol = strings.ToUpper(strings.TrimSpace(h.Symbol))
	h.Market = strings.ToUpper(strings.TrimSpace(h.Market))
	if h.Market == "" {
		if strings.EqualFold(h.Currency, "USD") {
			h.Market = "US"
		} else {
			h.Market = "IN"
		}
	}
	if h.Currency == "" {
		if h.Market == "US" {
			h.Currency = "USD"
		} else {
			h.Currency = "INR"
		}
	}
	existing, err := st.FindHolding(ctx, h.Broker, h.Symbol, h.Market)
	if err == sql.ErrNoRows {
		return st.CreateHolding(ctx, h)
	}
	if err != nil {
		return h, err
	}
	existing.Quantity = h.Quantity
	existing.AvgBuyPriceMinor = h.AvgBuyPriceMinor
	existing.Currency = h.Currency
	if h.LatestPriceMinor != nil {
		existing.LatestPriceMinor = h.LatestPriceMinor
	}
	return st.UpdateHolding(ctx, existing)
}

func EnsureBrokerageAccount(ctx context.Context, st store.Store, name, institution, currency string, cashMinor int64) (models.Account, error) {
	accounts, err := st.ListAccounts(ctx)
	if err != nil {
		return models.Account{}, err
	}
	for _, a := range accounts {
		if a.Type == models.AccountBrokerage && (strings.EqualFold(a.Institution, institution) || strings.EqualFold(a.Name, name)) && strings.EqualFold(a.Currency, currency) {
			a.BalanceMinor = cashMinor
			return st.UpdateAccount(ctx, a)
		}
	}
	return st.CreateAccount(ctx, models.Account{
		Name: name, Type: models.AccountBrokerage, Institution: institution, Currency: currency,
		BalanceMinor: cashMinor, IncludeInSafeToSpend: false,
	})
}

func Redact(s string) string {
	if s == "" {
		return ""
	}
	if len(s) <= 4 {
		return "****"
	}
	return s[:2] + strings.Repeat("*", len(s)-4) + s[len(s)-2:]
}

func MissingCreds(broker string) error {
	return fmt.Errorf("%s credentials are not configured", broker)
}
