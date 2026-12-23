-- name: ListFloorChanges :many
SELECT id, date, previous_amount_minor, new_amount_minor, reason, created_at
FROM floor_changes
ORDER BY date DESC, created_at DESC;

-- name: CreateFloorChange :one
INSERT INTO floor_changes (id, date, previous_amount_minor, new_amount_minor, reason, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, date, previous_amount_minor, new_amount_minor, reason, created_at;
