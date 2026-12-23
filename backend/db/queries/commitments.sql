-- name: ListCommitments :many
SELECT c.id, c.name, c.kind, c.amount_minor, c.due_day, c.remaining_installments, c.account_id, c.category, c.active, c.created_at, c.updated_at,
       COALESCE(p.paid, FALSE) AS paid_this_month
FROM commitments c
LEFT JOIN commitment_payments p ON p.commitment_id = c.id AND p.month = $1
ORDER BY c.due_day, c.name;

-- name: GetCommitment :one
SELECT id, name, kind, amount_minor, due_day, remaining_installments, account_id, category, active, created_at, updated_at
FROM commitments
WHERE id = $1;

-- name: CreateCommitment :one
INSERT INTO commitments (
  id, name, kind, amount_minor, due_day, remaining_installments, account_id, category, active, created_at, updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING id, name, kind, amount_minor, due_day, remaining_installments, account_id, category, active, created_at, updated_at;

-- name: UpdateCommitment :one
UPDATE commitments
SET name = $2,
    kind = $3,
    amount_minor = $4,
    due_day = $5,
    remaining_installments = $6,
    account_id = $7,
    category = $8,
    active = $9,
    updated_at = $10
WHERE id = $1
RETURNING id, name, kind, amount_minor, due_day, remaining_installments, account_id, category, active, created_at, updated_at;

-- name: DeleteCommitment :exec
DELETE FROM commitments WHERE id = $1;

-- name: UpsertCommitmentPayment :exec
INSERT INTO commitment_payments (commitment_id, month, paid, paid_at, transaction_id)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (commitment_id, month) DO UPDATE
SET paid = EXCLUDED.paid,
    paid_at = EXCLUDED.paid_at,
    transaction_id = EXCLUDED.transaction_id;
