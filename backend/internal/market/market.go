package market

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"finz/internal/clock"
	"finz/internal/models"
	"finz/internal/money"
	"finz/internal/store"
)

type Quote struct {
	Symbol     string `json:"symbol"`
	PriceMinor int64  `json:"price_minor"`
	Currency   string `json:"currency"`
	Source     string `json:"source"`
}

type FXQuote struct {
	Pair       string `json:"pair"`
	RateMicros int64  `json:"rate_micros"`
	Source     string `json:"source"`
}

type Provider interface {
	Quote(ctx context.Context, symbol, market, currency string) (Quote, error)
	USDINR(ctx context.Context) (FXQuote, error)
}

type RefreshResult struct {
	Updated     int              `json:"updated"`
	Failed      int              `json:"failed"`
	Offline     bool             `json:"offline"`
	FX          models.FXRate    `json:"fx"`
	Quotes      []Quote          `json:"quotes"`
	Holdings    []models.Holding `json:"holdings"`
	UsedCache   bool             `json:"used_cache"`
}

type Service struct {
	Store    store.Store
	Provider Provider
	TTL      time.Duration

	mu    sync.Mutex
	cache map[string]cachedQuote
	fx    *cachedFX
}

type cachedQuote struct {
	q  Quote
	at time.Time
}

type cachedFX struct {
	q  FXQuote
	at time.Time
}

func New(st store.Store, p Provider) *Service {
	if p == nil {
		p = NewPublicProvider()
	}
	return &Service{Store: st, Provider: p, TTL: 2 * time.Minute, cache: map[string]cachedQuote{}}
}

func YahooSymbol(symbol, market string) string {
	s := strings.ToUpper(strings.TrimSpace(symbol))
	if strings.Contains(s, ".") {
		return s
	}
	if strings.EqualFold(market, "US") {
		return s
	}
	if strings.HasSuffix(s, ".BO") {
		return s
	}
	return s + ".NS"
}

func (s *Service) Refresh(ctx context.Context) (RefreshResult, error) {
	out := RefreshResult{Quotes: []Quote{}, Holdings: []models.Holding{}}
	holdings, err := s.Store.ListHoldings(ctx)
	if err != nil {
		return out, err
	}
	fx, fxErr := s.liveFX(ctx)
	if fxErr != nil {
		cached, err := s.Store.GetFXRate(ctx, "USDINR")
		if err != nil && err != sql.ErrNoRows {
			return out, err
		}
		out.FX = cached
		out.Offline = true
		out.UsedCache = true
	} else {
		saved, err := s.Store.PutFXRate(ctx, models.FXRate{Pair: "USDINR", RateMicros: fx.RateMicros, AsOf: clock.FormatDate(clock.Today())})
		if err != nil {
			return out, err
		}
		out.FX = saved
	}

	seen := map[string]bool{}
	for _, h := range holdings {
		key := YahooSymbol(h.Symbol, h.Market)
		if seen[key] {
			// still apply cached/latest to this holding below
		}
		seen[key] = true
		q, err := s.liveQuote(ctx, h)
		if err != nil {
			if price, cur, _, cerr := s.Store.GetQuoteCache(ctx, key); cerr == nil {
				q = Quote{Symbol: key, PriceMinor: price, Currency: cur, Source: "cache"}
				out.UsedCache = true
			} else if h.LatestPriceMinor != nil {
				q = Quote{Symbol: key, PriceMinor: *h.LatestPriceMinor, Currency: h.Currency, Source: "holding"}
				out.UsedCache = true
			} else {
				out.Failed++
				continue
			}
			out.Offline = true
		} else {
			_ = s.Store.PutQuoteCache(ctx, key, q.PriceMinor, q.Currency, clock.Now().Format(time.RFC3339))
		}
		out.Quotes = append(out.Quotes, q)
		price := q.PriceMinor
		h.LatestPriceMinor = &price
		// Cost basis (avg_buy_price_minor) is never overwritten by a quote refresh.
		if _, err := s.Store.UpdateHolding(ctx, h); err != nil {
			return out, err
		}
		out.Updated++
	}
	listed, err := s.Store.ListHoldings(ctx)
	if err != nil {
		return out, err
	}
	out.Holdings = listed
	return out, nil
}

func (s *Service) liveQuote(ctx context.Context, h models.Holding) (Quote, error) {
	key := YahooSymbol(h.Symbol, h.Market)
	s.mu.Lock()
	if c, ok := s.cache[key]; ok && time.Since(c.at) < s.TTL {
		s.mu.Unlock()
		return c.q, nil
	}
	s.mu.Unlock()
	q, err := s.Provider.Quote(ctx, h.Symbol, h.Market, h.Currency)
	if err != nil {
		return Quote{}, err
	}
	s.mu.Lock()
	s.cache[key] = cachedQuote{q: q, at: time.Now()}
	s.mu.Unlock()
	return q, nil
}

func (s *Service) liveFX(ctx context.Context) (FXQuote, error) {
	s.mu.Lock()
	if s.fx != nil && time.Since(s.fx.at) < s.TTL {
		q := s.fx.q
		s.mu.Unlock()
		return q, nil
	}
	s.mu.Unlock()
	q, err := s.Provider.USDINR(ctx)
	if err != nil {
		return FXQuote{}, err
	}
	s.mu.Lock()
	s.fx = &cachedFX{q: q, at: time.Now()}
	s.mu.Unlock()
	return q, nil
}

type PublicProvider struct {
	HTTP      *http.Client
	QuoteBase string
	FXBase    string
	FXFallbacks []string
}

func NewPublicProvider() *PublicProvider {
	quote := strings.TrimRight(envOr("FINZ_QUOTE_BASE", "https://query1.finance.yahoo.com"), "/")
	fx := strings.TrimRight(envOr("FINZ_FX_BASE", "https://api.frankfurter.app"), "/")
	return &PublicProvider{
		HTTP:      &http.Client{Timeout: 8 * time.Second},
		QuoteBase: quote,
		FXBase:    fx,
		FXFallbacks: []string{
			strings.TrimRight(envOr("FINZ_FX_FALLBACK", "https://open.er-api.com"), "/"),
		},
	}
}

func envOr(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}

func (p *PublicProvider) Quote(ctx context.Context, symbol, market, currency string) (Quote, error) {
	ys := YahooSymbol(symbol, market)
	u := p.QuoteBase + "/v8/finance/chart/" + url.PathEscape(ys) + "?interval=1d&range=1d"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Quote{}, err
	}
	req.Header.Set("User-Agent", "Finz/1.0")
	resp, err := p.HTTP.Do(req)
	if err != nil {
		return Quote{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return Quote{}, err
	}
	if resp.StatusCode >= 300 {
		return Quote{}, fmt.Errorf("quote http %d", resp.StatusCode)
	}
	var wrap struct {
		Chart struct {
			Result []struct {
				Meta struct {
					RegularMarketPrice float64 `json:"regularMarketPrice"`
					Currency           string  `json:"currency"`
				} `json:"meta"`
			} `json:"result"`
		} `json:"chart"`
	}
	if err := json.Unmarshal(body, &wrap); err != nil {
		return Quote{}, err
	}
	if len(wrap.Chart.Result) == 0 || wrap.Chart.Result[0].Meta.RegularMarketPrice == 0 {
		return Quote{}, fmt.Errorf("no quote for %s", ys)
	}
	meta := wrap.Chart.Result[0].Meta
	cur := meta.Currency
	if cur == "" {
		cur = currency
	}
	price := money.RoundINR(meta.RegularMarketPrice)
	if strings.EqualFold(cur, "USD") || strings.EqualFold(currency, "USD") {
		price = int64(meta.RegularMarketPrice*100 + 0.5)
	}
	return Quote{Symbol: ys, PriceMinor: price, Currency: strings.ToUpper(cur), Source: "yahoo"}, nil
}

func (p *PublicProvider) USDINR(ctx context.Context) (FXQuote, error) {
	if q, err := p.frankfurter(ctx); err == nil {
		return q, nil
	}
	for _, base := range p.FXFallbacks {
		if q, err := p.erapi(ctx, base); err == nil {
			return q, nil
		}
	}
	return FXQuote{}, fmt.Errorf("usd/inr unavailable")
}

func (p *PublicProvider) frankfurter(ctx context.Context) (FXQuote, error) {
	u := p.FXBase + "/latest?from=USD&to=INR"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return FXQuote{}, err
	}
	resp, err := p.HTTP.Do(req)
	if err != nil {
		return FXQuote{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return FXQuote{}, err
	}
	if resp.StatusCode >= 300 {
		return FXQuote{}, fmt.Errorf("fx http %d", resp.StatusCode)
	}
	var wrap struct {
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.Unmarshal(body, &wrap); err != nil {
		return FXQuote{}, err
	}
	rate := wrap.Rates["INR"]
	if rate == 0 {
		return FXQuote{}, fmt.Errorf("missing INR rate")
	}
	return FXQuote{Pair: "USDINR", RateMicros: int64(rate*1_000_000 + 0.5), Source: "frankfurter"}, nil
}

func (p *PublicProvider) erapi(ctx context.Context, base string) (FXQuote, error) {
	u := strings.TrimRight(base, "/") + "/v6/latest/USD"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return FXQuote{}, err
	}
	resp, err := p.HTTP.Do(req)
	if err != nil {
		return FXQuote{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return FXQuote{}, err
	}
	if resp.StatusCode >= 300 {
		return FXQuote{}, fmt.Errorf("fx fallback http %d", resp.StatusCode)
	}
	var wrap struct {
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.Unmarshal(body, &wrap); err != nil {
		return FXQuote{}, err
	}
	rate := wrap.Rates["INR"]
	if rate == 0 {
		return FXQuote{}, fmt.Errorf("missing INR rate")
	}
	return FXQuote{Pair: "USDINR", RateMicros: int64(rate*1_000_000 + 0.5), Source: "er-api"}, nil
}
