-- name: ListHoldings :many
SELECT id, broker, symbol, market, quantity, avg_buy_price_minor, currency, latest_price_minor, created_at, updated_at
FROM holdings
ORDER BY market, symbol;

-- name: GetHolding :one
SELECT id, broker, symbol, market, quantity, avg_buy_price_minor, currency, latest_price_minor, created_at, updated_at
FROM holdings
WHERE id = $1;

-- name: FindHolding :one
SELECT id, broker, symbol, market, quantity, avg_buy_price_minor, currency, latest_price_minor, created_at, updated_at
FROM holdings
WHERE broker = $1 AND symbol = $2 AND market = $3
LIMIT 1;

-- name: CreateHolding :one
INSERT INTO holdings (
  id, broker, symbol, market, quantity, avg_buy_price_minor, currency, latest_price_minor, created_at, updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING id, broker, symbol, market, quantity, avg_buy_price_minor, currency, latest_price_minor, created_at, updated_at;

-- name: UpdateHolding :one
UPDATE holdings
SET broker = $2,
    symbol = $3,
    market = $4,
    quantity = $5,
    avg_buy_price_minor = $6,
    currency = $7,
    latest_price_minor = $8,
    updated_at = $9
WHERE id = $1
RETURNING id, broker, symbol, market, quantity, avg_buy_price_minor, currency, latest_price_minor, created_at, updated_at;

-- name: DeleteHolding :exec
DELETE FROM holdings WHERE id = $1;

-- name: GetFXRate :one
SELECT pair, rate_micros, as_of
FROM fx_rates
WHERE pair = $1;

-- name: PutFXRate :one
INSERT INTO fx_rates (pair, rate_micros, as_of)
VALUES ($1, $2, $3)
ON CONFLICT (pair) DO UPDATE
SET rate_micros = EXCLUDED.rate_micros,
    as_of = EXCLUDED.as_of
RETURNING pair, rate_micros, as_of;

-- name: PutQuoteCache :exec
INSERT INTO quote_cache (symbol, price_minor, currency, as_of)
VALUES ($1, $2, $3, $4)
ON CONFLICT (symbol) DO UPDATE
SET price_minor = EXCLUDED.price_minor,
    currency = EXCLUDED.currency,
    as_of = EXCLUDED.as_of;

-- name: GetQuoteCache :one
SELECT price_minor, currency, as_of
FROM quote_cache
WHERE symbol = $1;
