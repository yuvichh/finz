package zerodha

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"finz/internal/brokers"
	"finz/internal/models"
	"finz/internal/money"
	"finz/internal/store"
)

const (
	secretAPIKey      = "zerodha.api_key"
	secretAPISecret   = "zerodha.api_secret"
	secretAccessToken = "zerodha.access_token"
)

type Credentials struct {
	APIKey      string `json:"api_key"`
	APISecret   string `json:"api_secret"`
	AccessToken string `json:"access_token"`
}

type ZerodhaStatus struct {
	Configured     bool   `json:"configured"`
	HasAPIKey      bool   `json:"has_api_key"`
	HasAPISecret   bool   `json:"has_api_secret"`
	HasAccessToken bool   `json:"has_access_token"`
	APIKeyHint     string `json:"api_key_hint,omitempty"`
}

func SaveCredentials(ctx context.Context, st store.Store, apiKey, apiSecret string) error {
	apiKey = strings.TrimSpace(apiKey)
	apiSecret = strings.TrimSpace(apiSecret)
	if apiKey == "" || apiSecret == "" {
		return fmt.Errorf("api_key and api_secret are required")
	}
	if err := st.PutSecret(ctx, secretAPIKey, []byte(apiKey)); err != nil {
		return err
	}
	return st.PutSecret(ctx, secretAPISecret, []byte(apiSecret))
}

func SaveAccessToken(ctx context.Context, st store.Store, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return fmt.Errorf("access_token is required")
	}
	return st.PutSecret(ctx, secretAccessToken, []byte(token))
}

func LoadCredentials(ctx context.Context, st store.Store) (Credentials, error) {
	var c Credentials
	if b, err := st.GetSecret(ctx, secretAPIKey); err == nil {
		c.APIKey = string(b)
	}
	if b, err := st.GetSecret(ctx, secretAPISecret); err == nil {
		c.APISecret = string(b)
	}
	if b, err := st.GetSecret(ctx, secretAccessToken); err == nil {
		c.AccessToken = string(b)
	}
	return c, nil
}

func GetStatus(ctx context.Context, st store.Store) ZerodhaStatus {
	c, _ := LoadCredentials(ctx, st)
	return ZerodhaStatus{
		Configured:     c.APIKey != "" && c.APISecret != "",
		HasAPIKey:      c.APIKey != "",
		HasAPISecret:   c.APISecret != "",
		HasAccessToken: c.AccessToken != "",
		APIKeyHint:     brokers.Redact(c.APIKey),
	}
}

func LoginURLForStore(ctx context.Context, st store.Store) (string, error) {
	c, err := LoadCredentials(ctx, st)
	if err != nil {
		return "", err
	}
	if c.APIKey == "" {
		return "", brokers.MissingCreds("zerodha")
	}
	return NewClient().LoginURL(c.APIKey), nil
}

func ExchangeAndStore(ctx context.Context, st store.Store, requestToken, accessToken string) error {
	if strings.TrimSpace(accessToken) != "" {
		return SaveAccessToken(ctx, st, accessToken)
	}
	c, err := LoadCredentials(ctx, st)
	if err != nil {
		return err
	}
	if c.APIKey == "" || c.APISecret == "" {
		return brokers.MissingCreds("zerodha")
	}
	if strings.TrimSpace(requestToken) == "" {
		return fmt.Errorf("request_token is required")
	}
	sess, err := NewClient().ExchangeToken(ctx, c.APIKey, c.APISecret, requestToken)
	if err != nil {
		return err
	}
	return SaveAccessToken(ctx, st, sess.AccessToken)
}

func Sync(ctx context.Context, st store.Store) (brokers.SyncResult, error) {
	result := brokers.SyncResult{Broker: "zerodha", Holdings: []models.Holding{}, Currency: "INR"}
	c, err := LoadCredentials(ctx, st)
	if err != nil {
		return result, err
	}
	if c.APIKey == "" || c.AccessToken == "" {
		return result, brokers.MissingCreds("zerodha")
	}
	client := NewClient()
	holdings, err := client.Holdings(ctx, c.APIKey, c.AccessToken)
	if err != nil {
		return result, err
	}
	positions, err := client.Positions(ctx, c.APIKey, c.AccessToken)
	if err != nil {
		return result, err
	}
	margins, err := client.Margins(ctx, c.APIKey, c.AccessToken)
	if err != nil {
		return result, err
	}
	result.PositionsSeen = len(positions)
	seen := map[string]bool{}
	for _, h := range holdings {
		qty := h.Quantity + h.T1Quantity
		if qty == 0 || h.TradingSymbol == "" {
			continue
		}
		saved, err := upsertKite(ctx, st, h.TradingSymbol, h.Exchange, qty, h.AveragePrice, h.LastPrice)
		if err != nil {
			return result, err
		}
		seen[saved.Symbol] = true
		result.Holdings = append(result.Holdings, saved)
		result.HoldingsUpserted++
	}
	for _, p := range positions {
		if p.Quantity == 0 || p.TradingSymbol == "" {
			continue
		}
		if seen[strings.ToUpper(p.TradingSymbol)] {
			continue
		}
		saved, err := upsertKite(ctx, st, p.TradingSymbol, p.Exchange, p.Quantity, p.AveragePrice, p.LastPrice)
		if err != nil {
			return result, err
		}
		result.Holdings = append(result.Holdings, saved)
		result.HoldingsUpserted++
	}
	cash := CashMinor(margins)
	if _, err := brokers.EnsureBrokerageAccount(ctx, st, "Zerodha", "Zerodha", "INR", cash); err != nil {
		return result, err
	}
	result.CashMinor = &cash
	return result, nil
}

func upsertKite(ctx context.Context, st store.Store, symbol, exchange string, qty, avg, last float64) (models.Holding, error) {
	h := models.Holding{
		Broker: "zerodha", Symbol: symbol, Market: MarketForExchange(exchange),
		Quantity: qty, AvgBuyPriceMinor: money.RoundINR(avg), Currency: "INR",
	}
	if last > 0 {
		v := money.RoundINR(last)
		h.LatestPriceMinor = &v
	}
	return brokers.UpsertHolding(ctx, st, h)
}

func MustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
