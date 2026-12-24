-- name: GetActiveShoppingList :one
SELECT id, household_id, name, created_at, updated_at
FROM shopping_lists
WHERE household_id = $1
ORDER BY created_at ASC
LIMIT 1;

-- name: CreateShoppingList :one
INSERT INTO shopping_lists (household_id, name, created_at, updated_at)
VALUES ($1, $2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, household_id, name, created_at, updated_at;

-- name: ListShoppingItems :many
SELECT 
    si.id,
    si.household_id,
    si.list_id,
    si.name,
    si.quantity,
    si.unit,
    si.estimated_price,
    si.is_checked,
    si.checked_by_id,
    p.display_name AS checked_by_name,
    si.created_at,
    si.updated_at
FROM shopping_items si
LEFT JOIN profiles p ON p.id = si.checked_by_id
WHERE si.household_id = $1
ORDER BY si.is_checked ASC, si.created_at DESC;

-- name: CreateShoppingItem :one
INSERT INTO shopping_items (
    household_id, list_id, name, quantity, unit, estimated_price, is_checked, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, household_id, list_id, name, quantity, unit, estimated_price, is_checked, checked_by_id, created_at, updated_at;

-- name: ToggleShoppingItemChecked :one
UPDATE shopping_items
SET is_checked = $3, checked_by_id = $4, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2
RETURNING id, household_id, list_id, name, quantity, unit, estimated_price, is_checked, checked_by_id, created_at, updated_at;

-- name: DeleteShoppingItem :exec
DELETE FROM shopping_items
WHERE id = $1 AND household_id = $2;

-- name: ClearCheckedShoppingItems :exec
DELETE FROM shopping_items
WHERE household_id = $1 AND is_checked = true;
