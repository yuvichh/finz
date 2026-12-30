package zerodha

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"finz/internal/money"
)

const (
	defaultAPIBase   = "https://api.kite.trade"
	defaultLoginBase = "https://kite.zerodha.com"
)

type Client struct {
	HTTP      *http.Client
	APIBase   string
	LoginBase string
}

func NewClient() *Client {
	api := strings.TrimRight(envOr("FINZ_KITE_API_BASE", defaultAPIBase), "/")
	login := strings.TrimRight(envOr("FINZ_KITE_LOGIN_BASE", defaultLoginBase), "/")
	return &Client{
		HTTP:      &http.Client{Timeout: 12 * time.Second},
		APIBase:   api,
		LoginBase: login,
	}
}

func envOr(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}

func LoginURL(apiKey string) string {
	c := NewClient()
	return c.LoginURL(apiKey)
}

func (c *Client) LoginURL(apiKey string) string {
	u, _ := url.Parse(c.LoginBase + "/connect/login")
	q := u.Query()
	q.Set("v", "3")
	q.Set("api_key", apiKey)
	u.RawQuery = q.Encode()
	return u.String()
}

func Checksum(apiKey, requestToken, apiSecret string) string {
	sum := sha256.Sum256([]byte(apiKey + requestToken + apiSecret))
	return hex.EncodeToString(sum[:])
}

type Session struct {
	AccessToken string `json:"access_token"`
	UserID      string `json:"user_id"`
}

func (c *Client) ExchangeToken(ctx context.Context, apiKey, apiSecret, requestToken string) (Session, error) {
	form := url.Values{}
	form.Set("api_key", apiKey)
	form.Set("request_token", requestToken)
	form.Set("checksum", Checksum(apiKey, requestToken, apiSecret))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.APIBase+"/session/token", strings.NewReader(form.Encode()))
	if err != nil {
		return Session{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Kite-Version", "3")
	var wrap struct {
		Status  string  `json:"status"`
		Message string  `json:"message"`
		Data    Session `json:"data"`
	}
	if err := c.do(req, "", "", &wrap); err != nil {
		return Session{}, err
	}
	if wrap.Data.AccessToken == "" {
		return Session{}, fmt.Errorf("zerodha session exchange failed")
	}
	return wrap.Data, nil
}

type Holding struct {
	TradingSymbol string  `json:"tradingsymbol"`
	Exchange      string  `json:"exchange"`
	Quantity      float64 `json:"quantity"`
	T1Quantity    float64 `json:"t1_quantity"`
	AveragePrice  float64 `json:"average_price"`
	LastPrice     float64 `json:"last_price"`
}

type Position struct {
	TradingSymbol string  `json:"tradingsymbol"`
	Exchange      string  `json:"exchange"`
	Quantity      float64 `json:"quantity"`
	AveragePrice  float64 `json:"average_price"`
	LastPrice     float64 `json:"last_price"`
	Product       string  `json:"product"`
}

type Margins struct {
	Equity struct {
		Available struct {
			Cash        float64 `json:"cash"`
			LiveBalance float64 `json:"live_balance"`
		} `json:"available"`
		Net float64 `json:"net"`
	} `json:"equity"`
}

func (c *Client) Holdings(ctx context.Context, apiKey, accessToken string) ([]Holding, error) {
	var wrap struct {
		Data []Holding `json:"data"`
	}
	if err := c.get(ctx, "/portfolio/holdings", apiKey, accessToken, &wrap); err != nil {
		return nil, err
	}
	return wrap.Data, nil
}

func (c *Client) Positions(ctx context.Context, apiKey, accessToken string) ([]Position, error) {
	var wrap struct {
		Data struct {
			Net []Position `json:"net"`
			Day []Position `json:"day"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/portfolio/positions", apiKey, accessToken, &wrap); err != nil {
		return nil, err
	}
	return wrap.Data.Net, nil
}

func (c *Client) Margins(ctx context.Context, apiKey, accessToken string) (Margins, error) {
	var wrap struct {
		Data Margins `json:"data"`
	}
	if err := c.get(ctx, "/user/margins", apiKey, accessToken, &wrap); err != nil {
		return Margins{}, err
	}
	return wrap.Data, nil
}

func CashMinor(m Margins) int64 {
	cash := m.Equity.Available.Cash
	if cash == 0 {
		cash = m.Equity.Available.LiveBalance
	}
	if cash == 0 {
		cash = m.Equity.Net
	}
	return money.RoundINR(cash)
}

func (c *Client) get(ctx context.Context, path, apiKey, accessToken string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.APIBase+path, nil)
	if err != nil {
		return err
	}
	return c.do(req, apiKey, accessToken, dest)
}

func (c *Client) do(req *http.Request, apiKey, accessToken string, dest any) error {
	req.Header.Set("X-Kite-Version", "3")
	if apiKey != "" && accessToken != "" {
		req.Header.Set("Authorization", "token "+apiKey+":"+accessToken)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("zerodha http %d", resp.StatusCode)
	}
	if dest == nil {
		return nil
	}
	return json.Unmarshal(body, dest)
}

func MarketForExchange(exchange string) string {
	switch strings.ToUpper(exchange) {
	case "BSE":
		return "IN"
	default:
		return "IN"
	}
}
