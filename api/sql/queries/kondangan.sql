-- name: ListKondanganByHousehold :many
SELECT 
    k.id,
    k.household_id,
    k.type,
    k.person_name,
    k.event_name,
    k.event_date,
    k.amount,
    k.gift_item,
    k.notes,
    k.transaction_id,
    k.created_at,
    k.updated_at
FROM kondangan_records k
WHERE k.household_id = $1 
  AND k.deleted_at IS NULL
  AND ($2::TEXT IS NULL OR k.type::TEXT = $2)
  AND ($3::TEXT IS NULL OR k.person_name ILIKE '%' || $3 || '%' OR k.event_name ILIKE '%' || $3 || '%')
ORDER BY k.event_date DESC, k.created_at DESC;

-- name: GetKondanganByID :one
SELECT id, household_id, type, person_name, event_name, event_date, amount, gift_item, notes, transaction_id, created_at, updated_at
FROM kondangan_records
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL
LIMIT 1;

-- name: CreateKondangan :one
INSERT INTO kondangan_records (
    household_id, type, person_name, event_name, event_date, amount, gift_item, notes, transaction_id,
    created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, household_id, type, person_name, event_name, event_date, amount, gift_item, notes, transaction_id, created_at, updated_at;

-- name: UpdateKondangan :one
UPDATE kondangan_records
SET 
    type = $3,
    person_name = $4,
    event_name = $5,
    event_date = $6,
    amount = $7,
    gift_item = $8,
    notes = $9,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL
RETURNING id, household_id, type, person_name, event_name, event_date, amount, gift_item, notes, transaction_id, created_at, updated_at;

-- name: SoftDeleteKondangan :exec
UPDATE kondangan_records
SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2;

-- name: GetKondanganSummary :one
SELECT 
    COALESCE(SUM(CASE WHEN type = 'RECEIVED' THEN amount ELSE 0 END), 0)::BIGINT AS total_received,
    COALESCE(SUM(CASE WHEN type = 'GIVEN' THEN amount ELSE 0 END), 0)::BIGINT AS total_given,
    COUNT(CASE WHEN type = 'RECEIVED' THEN 1 END) AS count_received,
    COUNT(CASE WHEN type = 'GIVEN' THEN 1 END) AS count_given
FROM kondangan_records
WHERE household_id = $1 AND deleted_at IS NULL;
