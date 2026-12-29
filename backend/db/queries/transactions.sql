-- name: ListTransactions :many
SELECT id, account_id, amount_minor, type, category, note, occurred_on, created_at, updated_at, client_id
FROM transactions
WHERE (sqlc.narg(month)::text IS NULL OR to_char(occurred_on, 'YYYY-MM') = sqlc.narg(month))
  AND (sqlc.narg(account_id)::text IS NULL OR account_id = sqlc.narg(account_id))
  AND (sqlc.narg(category)::text IS NULL OR category = sqlc.narg(category))
  AND (sqlc.narg(type)::text IS NULL OR type = sqlc.narg(type))
  AND (
    sqlc.narg(query)::text IS NULL
    OR note LIKE '%' || sqlc.narg(query) || '%'
    OR category LIKE '%' || sqlc.narg(query) || '%'
  )
ORDER BY occurred_on DESC, created_at DESC
LIMIT sqlc.narg(limit_count);

-- name: GetTransaction :one
SELECT id, account_id, amount_minor, type, category, note, occurred_on, created_at, updated_at, client_id
FROM transactions
WHERE id = $1;

-- name: GetTransactionByClientID :one
SELECT id, account_id, amount_minor, type, category, note, occurred_on, created_at, updated_at, client_id
FROM transactions
WHERE client_id = $1;

-- name: CreateTransaction :one
INSERT INTO transactions (
  id, account_id, amount_minor, type, category, note, occurred_on, created_at, updated_at, client_id
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING id, account_id, amount_minor, type, category, note, occurred_on, created_at, updated_at, client_id;

-- name: UpdateTransaction :one
UPDATE transactions
SET account_id = $2,
    amount_minor = $3,
    type = $4,
    category = $5,
    note = $6,
    occurred_on = $7,
    updated_at = $8
WHERE id = $1
RETURNING id, account_id, amount_minor, type, category, note, occurred_on, created_at, updated_at, client_id;

-- name: DeleteTransaction :exec
DELETE FROM transactions WHERE id = $1;

-- name: ListTransactionAmountsSince :many
SELECT amount_minor, type
FROM transactions
WHERE account_id = $1
  AND (occurred_on > $2 OR (occurred_on = $3 AND created_at > $4));

-- name: ListTransactionAmountsAfterDate :many
SELECT amount_minor, type
FROM transactions
WHERE account_id = $1
  AND occurred_on > $2;
