-- name: ListAssetsByHousehold :many
SELECT 
    id, household_id, name, type, brand_model, purchase_date, purchase_price,
    serial_number, warranty_expiry, license_plate, current_mileage, note,
    created_at, updated_at
FROM assets
WHERE household_id = $1 AND deleted_at IS NULL
ORDER BY type ASC, name ASC;

-- name: GetAssetByID :one
SELECT 
    id, household_id, name, type, brand_model, purchase_date, purchase_price,
    serial_number, warranty_expiry, license_plate, current_mileage, note,
    created_at, updated_at
FROM assets
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL
LIMIT 1;

-- name: CreateAsset :one
INSERT INTO assets (
    household_id, name, type, brand_model, purchase_date, purchase_price,
    serial_number, warranty_expiry, license_plate, current_mileage, note,
    created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, household_id, name, type, brand_model, purchase_date, purchase_price, serial_number, warranty_expiry, license_plate, current_mileage, note, created_at, updated_at;

-- name: UpdateAsset :one
UPDATE assets
SET 
    name = $3,
    type = $4,
    brand_model = $5,
    purchase_date = $6,
    purchase_price = $7,
    serial_number = $8,
    warranty_expiry = $9,
    license_plate = $10,
    current_mileage = $11,
    note = $12,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL
RETURNING id, household_id, name, type, brand_model, purchase_date, purchase_price, serial_number, warranty_expiry, license_plate, current_mileage, note, created_at, updated_at;

-- name: SoftDeleteAsset :exec
UPDATE assets
SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2;

-- name: ListAssetServiceLogs :many
SELECT 
    id, asset_id, household_id, service_date, mileage, service_center, description, cost,
    transaction_id, next_due_date, next_mileage, created_at, updated_at
FROM asset_service_logs
WHERE asset_id = $1 AND household_id = $2
ORDER BY service_date DESC, created_at DESC;

-- name: CreateAssetServiceLog :one
INSERT INTO asset_service_logs (
    asset_id, household_id, service_date, mileage, service_center, description, cost,
    transaction_id, next_due_date, next_mileage, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, asset_id, household_id, service_date, mileage, service_center, description, cost, transaction_id, next_due_date, next_mileage, created_at, updated_at;
