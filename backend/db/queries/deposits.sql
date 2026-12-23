-- name: ListDeposits :many
SELECT id, institution, type, principal_minor, monthly_installment_minor, annual_rate_bps, compounding_per_year, start_date, maturity_date, currency, created_at, updated_at
FROM deposits
ORDER BY maturity_date;

-- name: GetDeposit :one
SELECT id, institution, type, principal_minor, monthly_installment_minor, annual_rate_bps, compounding_per_year, start_date, maturity_date, currency, created_at, updated_at
FROM deposits
WHERE id = $1;

-- name: CreateDeposit :one
INSERT INTO deposits (
  id, institution, type, principal_minor, monthly_installment_minor, annual_rate_bps, compounding_per_year, start_date, maturity_date, currency, created_at, updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
RETURNING id, institution, type, principal_minor, monthly_installment_minor, annual_rate_bps, compounding_per_year, start_date, maturity_date, currency, created_at, updated_at;

-- name: UpdateDeposit :one
UPDATE deposits
SET institution = $2,
    type = $3,
    principal_minor = $4,
    monthly_installment_minor = $5,
    annual_rate_bps = $6,
    compounding_per_year = $7,
    start_date = $8,
    maturity_date = $9,
    currency = $10,
    updated_at = $11
WHERE id = $1
RETURNING id, institution, type, principal_minor, monthly_installment_minor, annual_rate_bps, compounding_per_year, start_date, maturity_date, currency, created_at, updated_at;

-- name: DeleteDeposit :exec
DELETE FROM deposits WHERE id = $1;
