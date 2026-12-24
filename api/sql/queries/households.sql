-- name: GetHouseholdByID :one
SELECT id, name, period_start_day, ical_token, created_at, updated_at
FROM households
WHERE id = $1 LIMIT 1;

-- name: GetHouseholdByICalToken :one
SELECT id, name, period_start_day, ical_token, created_at, updated_at
FROM households
WHERE ical_token = $1 LIMIT 1;

-- name: GetProfileByID :one
SELECT id, household_id, display_name, role, created_at, updated_at
FROM profiles
WHERE id = $1 LIMIT 1;

-- name: GetProfilesByHouseholdID :many
SELECT id, household_id, display_name, role, created_at, updated_at
FROM profiles
WHERE household_id = $1
ORDER BY created_at ASC;

-- name: UpdateHouseholdPeriodStartDay :exec
UPDATE households
SET period_start_day = $2, updated_at = CURRENT_TIMESTAMP
WHERE id = $1;
