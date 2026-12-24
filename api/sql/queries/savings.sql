-- name: ListSavingsGoalsByHousehold :many
SELECT id, household_id, name, target_amount, saved_amount, deadline, created_at, updated_at
FROM savings_goals
WHERE household_id = $1 AND deleted_at IS NULL
ORDER BY deadline ASC NULLS LAST;

-- name: GetSavingsGoalByID :one
SELECT id, household_id, name, target_amount, saved_amount, deadline, created_at, updated_at
FROM savings_goals
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL
LIMIT 1;

-- name: CreateSavingsGoal :one
INSERT INTO savings_goals (household_id, name, target_amount, saved_amount, deadline, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, household_id, name, target_amount, saved_amount, deadline, created_at, updated_at;

-- name: UpdateSavingsGoal :one
UPDATE savings_goals
SET name = $3, target_amount = $4, saved_amount = $5, deadline = $6, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL
RETURNING id, household_id, name, target_amount, saved_amount, deadline, created_at, updated_at;

-- name: UpdateSavingsAmount :one
UPDATE savings_goals
SET saved_amount = saved_amount + $3, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL
RETURNING id, household_id, name, target_amount, saved_amount, deadline, created_at, updated_at;

-- name: SoftDeleteSavingsGoal :exec
UPDATE savings_goals
SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2;
