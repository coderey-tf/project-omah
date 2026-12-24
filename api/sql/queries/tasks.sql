-- name: ListTasksByHousehold :many
SELECT 
    t.id,
    t.household_id,
    t.title,
    t.recurrence,
    t.due_date,
    t.is_completed,
    t.assignee_id,
    p.display_name AS assignee_name,
    t.created_at,
    t.updated_at
FROM tasks t
LEFT JOIN profiles p ON p.id = t.assignee_id
WHERE t.household_id = $1
ORDER BY t.is_completed ASC, t.due_date ASC NULLS LAST;

-- name: GetTaskByID :one
SELECT id, household_id, title, recurrence, due_date, is_completed, assignee_id, created_at, updated_at
FROM tasks
WHERE id = $1 AND household_id = $2
LIMIT 1;

-- name: CreateTask :one
INSERT INTO tasks (household_id, title, recurrence, due_date, is_completed, assignee_id, created_at, updated_at)
VALUES ($1, $2, $3, $4, false, $5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, household_id, title, recurrence, due_date, is_completed, assignee_id, created_at, updated_at;

-- name: UpdateTask :one
UPDATE tasks
SET title = $3, recurrence = $4, due_date = $5, assignee_id = $6, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2
RETURNING id, household_id, title, recurrence, due_date, is_completed, assignee_id, created_at, updated_at;

-- name: ToggleTaskCompleted :one
UPDATE tasks
SET is_completed = $3, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2
RETURNING id, household_id, title, recurrence, due_date, is_completed, assignee_id, created_at, updated_at;

-- name: DeleteTask :exec
DELETE FROM tasks
WHERE id = $1 AND household_id = $2;
