-- name: ListSavingsGoals :many
SELECT id, name, target_amount_minor, current_saved_minor, target_date, monthly_contribution_minor, created_at, updated_at
FROM savings_goals
ORDER BY name;

-- name: GetSavingsGoal :one
SELECT id, name, target_amount_minor, current_saved_minor, target_date, monthly_contribution_minor, created_at, updated_at
FROM savings_goals
WHERE id = $1;

-- name: CreateSavingsGoal :one
INSERT INTO savings_goals (
  id, name, target_amount_minor, current_saved_minor, target_date, monthly_contribution_minor, created_at, updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING id, name, target_amount_minor, current_saved_minor, target_date, monthly_contribution_minor, created_at, updated_at;

-- name: UpdateSavingsGoal :one
UPDATE savings_goals
SET name = $2,
    target_amount_minor = $3,
    current_saved_minor = $4,
    target_date = $5,
    monthly_contribution_minor = $6,
    updated_at = $7
WHERE id = $1
RETURNING id, name, target_amount_minor, current_saved_minor, target_date, monthly_contribution_minor, created_at, updated_at;

-- name: ContributeSavingsGoal :one
UPDATE savings_goals
SET current_saved_minor = current_saved_minor + $2,
    updated_at = $3
WHERE id = $1
RETURNING id, name, target_amount_minor, current_saved_minor, target_date, monthly_contribution_minor, created_at, updated_at;

-- name: DeleteSavingsGoal :exec
DELETE FROM savings_goals WHERE id = $1;
