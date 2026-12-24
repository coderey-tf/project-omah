-- name: ListBudgetsByHousehold :many
SELECT 
    b.id,
    b.household_id,
    b.category_id,
    c.name AS category_name,
    c.icon AS category_icon,
    b.limit_amount,
    b.effective_from,
    b.created_at,
    b.updated_at
FROM budgets b
JOIN categories c ON c.id = b.category_id
WHERE b.household_id = $1
ORDER BY c.name ASC;

-- name: UpsertBudget :one
INSERT INTO budgets (household_id, category_id, limit_amount, effective_from, created_at, updated_at)
VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (category_id, effective_from)
DO UPDATE SET limit_amount = EXCLUDED.limit_amount, updated_at = CURRENT_TIMESTAMP
RETURNING id, household_id, category_id, limit_amount, effective_from, created_at, updated_at;

-- name: DeleteBudget :exec
DELETE FROM budgets
WHERE id = $1 AND household_id = $2;
