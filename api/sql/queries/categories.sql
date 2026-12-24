-- name: ListCategoriesByHousehold :many
SELECT id, household_id, name, kind, icon, is_archived, created_at, updated_at
FROM categories
WHERE household_id = $1 AND ($2::BOOLEAN OR is_archived = false)
ORDER BY kind ASC, name ASC;

-- name: GetCategoryByID :one
SELECT id, household_id, name, kind, icon, is_archived, created_at, updated_at
FROM categories
WHERE id = $1 AND household_id = $2
LIMIT 1;

-- name: CreateCategory :one
INSERT INTO categories (household_id, name, kind, icon, is_archived, created_at, updated_at)
VALUES ($1, $2, $3, $4, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, household_id, name, kind, icon, is_archived, created_at, updated_at;

-- name: UpdateCategory :one
UPDATE categories
SET name = $3, icon = $4, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2
RETURNING id, household_id, name, kind, icon, is_archived, created_at, updated_at;

-- name: ArchiveCategory :exec
UPDATE categories
SET is_archived = $3, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2;

-- name: CountCategoryUsage :one
SELECT 
    (SELECT COUNT(*) FROM transactions WHERE category_id = $1 AND deleted_at IS NULL) +
    (SELECT COUNT(*) FROM budgets WHERE category_id = $1) +
    (SELECT COUNT(*) FROM recurring_bills WHERE category_id = $1 AND deleted_at IS NULL) AS total_usage;
