-- name: LatestCheckin :one
SELECT id, checked_at, notes
FROM balance_checkins
ORDER BY checked_at DESC
LIMIT 1;

-- name: LatestCheckinForAccount :one
SELECT c.id, c.checked_at, c.notes, b.account_id, b.reported_balance_minor
FROM balance_checkins c
JOIN checkin_balances b ON b.checkin_id = c.id
WHERE b.account_id = $1
ORDER BY c.checked_at DESC
LIMIT 1;

-- name: CreateCheckin :one
INSERT INTO balance_checkins (id, checked_at, notes)
VALUES ($1, $2, $3)
RETURNING id, checked_at, notes;

-- name: CreateCheckinBalance :exec
INSERT INTO checkin_balances (checkin_id, account_id, reported_balance_minor)
VALUES ($1, $2, $3);
