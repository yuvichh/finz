package indmoney

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultINBase = "https://api.indstocks.com"
	defaultUSBase = "https://api.indmoney.com/global"
)

type Client struct {
	HTTP   *http.Client
	INBase string
	USBase string
}

func NewClient() *Client {
	return &Client{
		HTTP:   &http.Client{Timeout: 12 * time.Second},
		INBase: strings.TrimRight(envOr("FINZ_INDSTOCKS_BASE", defaultINBase), "/"),
		USBase: strings.TrimRight(envOr("FINZ_INDMONEY_GLOBAL_BASE", defaultUSBase), "/"),
	}
}

func envOr(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}

type INHolding struct {
	Symbol   string  `json:"symbol"`
	TotalQty float64 `json:"total_qty"`
	AvgPrice float64 `json:"avg_price"`
}

type USHolding struct {
	Symbol   string  `json:"symbol"`
	Quantity float64 `json:"quantity"`
	AvgPrice float64 `json:"avg_price"`
	IsActive bool    `json:"is_active"`
}

func (c *Client) IndianHoldings(ctx context.Context, token string) ([]INHolding, error) {
	var wrap struct {
		Data []INHolding `json:"data"`
	}
	if err := c.get(ctx, c.INBase+"/portfolio/holdings", token, &wrap); err != nil {
		return nil, err
	}
	return wrap.Data, nil
}

func (c *Client) USHoldings(ctx context.Context, token string) ([]USHolding, error) {
	var all []USHolding
	offset := 0
	for {
		q := url.Values{}
		q.Set("is_active", "true")
		q.Set("limit", "10")
		q.Set("offset", strconv.Itoa(offset))
		var wrap struct {
			Data struct {
				Holdings   []USHolding `json:"holdings"`
				NextOffset int         `json:"next_offset"`
				HasMore    bool        `json:"has_more"`
			} `json:"data"`
		}
		if err := c.get(ctx, c.USBase+"/v1/portfolio?"+q.Encode(), token, &wrap); err != nil {
			return nil, err
		}
		all = append(all, wrap.Data.Holdings...)
		if !wrap.Data.HasMore {
			break
		}
		if wrap.Data.NextOffset <= offset {
			offset += len(wrap.Data.Holdings)
		} else {
			offset = wrap.Data.NextOffset
		}
		if len(wrap.Data.Holdings) == 0 {
			break
		}
	}
	return all, nil
}

func (c *Client) get(ctx context.Context, rawURL, token string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", token)
	req.Header.Set("Accept", "application/json")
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
		return fmt.Errorf("indmoney http %d", resp.StatusCode)
	}
	return json.Unmarshal(body, dest)
}
