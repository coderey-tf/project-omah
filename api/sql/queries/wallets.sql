-- name: ListWalletsByHousehold :many
SELECT 
    w.id,
    w.household_id,
    w.name,
    w.type,
    w.opening_balance,
    w.created_at,
    w.updated_at,
    (
        w.opening_balance +
        COALESCE(SUM(CASE WHEN t.type = 'INCOME' AND t.wallet_id = w.id THEN t.amount ELSE 0 END), 0) -
        COALESCE(SUM(CASE WHEN t.type = 'EXPENSE' AND t.wallet_id = w.id THEN t.amount ELSE 0 END), 0) +
        COALESCE(SUM(CASE WHEN t.type = 'TRANSFER' AND t.to_wallet_id = w.id THEN t.amount ELSE 0 END), 0) -
        COALESCE(SUM(CASE WHEN t.type = 'TRANSFER' AND t.wallet_id = w.id THEN t.amount ELSE 0 END), 0)
    )::BIGINT AS current_balance
FROM wallets w
LEFT JOIN transactions t ON (t.wallet_id = w.id OR t.to_wallet_id = w.id) AND t.deleted_at IS NULL
WHERE w.household_id = $1 AND w.deleted_at IS NULL
GROUP BY w.id, w.household_id, w.name, w.type, w.opening_balance, w.created_at, w.updated_at
ORDER BY w.name ASC;

-- name: GetWalletByID :one
SELECT id, household_id, name, type, opening_balance, created_at, updated_at
FROM wallets
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL
LIMIT 1;

-- name: CreateWallet :one
INSERT INTO wallets (household_id, name, type, opening_balance, created_at, updated_at)
VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, household_id, name, type, opening_balance, created_at, updated_at;

-- name: UpdateWallet :one
UPDATE wallets
SET name = $3, type = $4, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL
RETURNING id, household_id, name, type, opening_balance, created_at, updated_at;

-- name: CountWalletTransactions :one
SELECT COUNT(*)
FROM transactions
WHERE (wallet_id = $1 OR to_wallet_id = $1) AND deleted_at IS NULL;

-- name: SoftDeleteWallet :exec
UPDATE wallets
SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2;

-- name: HardDeleteWallet :exec
DELETE FROM wallets
WHERE id = $1 AND household_id = $2;
