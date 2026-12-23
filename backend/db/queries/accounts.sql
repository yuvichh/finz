-- name: ListAccounts :many
SELECT id, name, type, institution, currency, balance_minor, include_in_safe_to_spend, statement_day, due_day, notes, created_at, updated_at
FROM accounts
ORDER BY type, name;

-- name: GetAccount :one
SELECT id, name, type, institution, currency, balance_minor, include_in_safe_to_spend, statement_day, due_day, notes, created_at, updated_at
FROM accounts
WHERE id = $1;

-- name: CreateAccount :one
INSERT INTO accounts (
  id, name, type, institution, currency, balance_minor, include_in_safe_to_spend, statement_day, due_day, notes, created_at, updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
RETURNING id, name, type, institution, currency, balance_minor, include_in_safe_to_spend, statement_day, due_day, notes, created_at, updated_at;

-- name: UpdateAccount :one
UPDATE accounts
SET name = $2,
    type = $3,
    institution = $4,
    currency = $5,
    balance_minor = $6,
    include_in_safe_to_spend = $7,
    statement_day = $8,
    due_day = $9,
    notes = $10,
    updated_at = $11
WHERE id = $1
RETURNING id, name, type, institution, currency, balance_minor, include_in_safe_to_spend, statement_day, due_day, notes, created_at, updated_at;

-- name: DeleteAccount :exec
DELETE FROM accounts WHERE id = $1;

-- name: SetAccountBalance :exec
UPDATE accounts
SET balance_minor = $2,
    updated_at = $3
WHERE id = $1;
