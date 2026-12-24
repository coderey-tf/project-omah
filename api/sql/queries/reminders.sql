-- name: ListRemindersByHousehold :many
SELECT id, household_id, title, event_date, recurrence, remind_days_before, created_at, updated_at
FROM reminders
WHERE household_id = $1
ORDER BY event_date ASC;

-- name: GetReminderByID :one
SELECT id, household_id, title, event_date, recurrence, remind_days_before, created_at, updated_at
FROM reminders
WHERE id = $1 AND household_id = $2
LIMIT 1;

-- name: CreateReminder :one
INSERT INTO reminders (household_id, title, event_date, recurrence, remind_days_before, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, household_id, title, event_date, recurrence, remind_days_before, created_at, updated_at;

-- name: UpdateReminder :one
UPDATE reminders
SET title = $3, event_date = $4, recurrence = $5, remind_days_before = $6, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2
RETURNING id, household_id, title, event_date, recurrence, remind_days_before, created_at, updated_at;

-- name: DeleteReminder :exec
DELETE FROM reminders
WHERE id = $1 AND household_id = $2;
