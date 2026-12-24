-- name: ListTransactions :many
SELECT 
    t.id,
    t.household_id,
    t.type,
    t.amount,
    t.category_id,
    c.name AS category_name,
    c.icon AS category_icon,
    t.wallet_id,
    w.name AS wallet_name,
    t.to_wallet_id,
    tw.name AS to_wallet_name,
    t.occurred_on,
    t.note,
    t.created_by_id,
    p.display_name AS created_by_name,
    t.created_at,
    t.updated_at
FROM transactions t
LEFT JOIN categories c ON c.id = t.category_id
LEFT JOIN wallets w ON w.id = t.wallet_id
LEFT JOIN wallets tw ON tw.id = t.to_wallet_id
LEFT JOIN profiles p ON p.id = t.created_by_id
WHERE t.household_id = $1 
  AND t.deleted_at IS NULL
  AND ($2::TEXT IS NULL OR t.type::TEXT = $2)
  AND ($3::UUID IS NULL OR t.wallet_id = $3 OR t.to_wallet_id = $3)
  AND ($4::UUID IS NULL OR t.category_id = $4)
  AND ($5::DATE IS NULL OR t.occurred_on >= $5)
  AND ($6::DATE IS NULL OR t.occurred_on <= $6)
ORDER BY t.occurred_on DESC, t.created_at DESC
LIMIT $7 OFFSET $8;

-- name: GetTransactionByID :one
SELECT 
    t.id,
    t.household_id,
    t.type,
    t.amount,
    t.category_id,
    c.name AS category_name,
    t.wallet_id,
    w.name AS wallet_name,
    t.to_wallet_id,
    tw.name AS to_wallet_name,
    t.occurred_on,
    t.note,
    t.created_by_id,
    t.created_at,
    t.updated_at
FROM transactions t
LEFT JOIN categories c ON c.id = t.category_id
LEFT JOIN wallets w ON w.id = t.wallet_id
LEFT JOIN wallets tw ON tw.id = t.to_wallet_id
WHERE t.id = $1 AND t.household_id = $2 AND t.deleted_at IS NULL
LIMIT 1;

-- name: CreateTransaction :one
INSERT INTO transactions (
    household_id, type, amount, category_id, wallet_id, to_wallet_id,
    occurred_on, note, created_by_id, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, household_id, type, amount, category_id, wallet_id, to_wallet_id, occurred_on, note, created_by_id, created_at, updated_at;

-- name: UpdateTransaction :one
UPDATE transactions
SET 
    type = $3,
    amount = $4,
    category_id = $5,
    wallet_id = $6,
    to_wallet_id = $7,
    occurred_on = $8,
    note = $9,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL
RETURNING id, household_id, type, amount, category_id, wallet_id, to_wallet_id, occurred_on, note, created_by_id, created_at, updated_at;

-- name: SoftDeleteTransaction :exec
UPDATE transactions
SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2;

-- name: GetMonthlySummary :one
SELECT 
    COALESCE(SUM(CASE WHEN type = 'INCOME' THEN amount ELSE 0 END), 0)::BIGINT AS total_income,
    COALESCE(SUM(CASE WHEN type = 'EXPENSE' THEN amount ELSE 0 END), 0)::BIGINT AS total_expense
FROM transactions
WHERE household_id = $1 
  AND deleted_at IS NULL
  AND occurred_on >= $2 
  AND occurred_on <= $3;
