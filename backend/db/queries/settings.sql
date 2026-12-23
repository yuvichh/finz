-- name: GetSettings :one
SELECT payday_day, timezone, current_floor_minor
FROM settings
WHERE id = 1;

-- name: UpdateSettings :one
UPDATE settings
SET payday_day = $1,
    current_floor_minor = $2
WHERE id = 1
RETURNING payday_day, timezone, current_floor_minor;

-- name: ResetSettings :exec
UPDATE settings
SET payday_day = 30,
    current_floor_minor = 0
WHERE id = 1;
