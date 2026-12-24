-- name: ListDocumentsByHousehold :many
SELECT 
    v.id,
    v.household_id,
    v.title,
    v.category,
    v.file_path,
    v.file_size,
    v.mime_type,
    v.description,
    v.expiry_date,
    v.reminder_id,
    v.created_by_id,
    p.display_name AS created_by_name,
    v.created_at,
    v.updated_at
FROM document_vaults v
LEFT JOIN profiles p ON p.id = v.created_by_id
WHERE v.household_id = $1 AND v.deleted_at IS NULL
ORDER BY v.category ASC, v.created_at DESC;

-- name: GetDocumentByID :one
SELECT 
    id, household_id, title, category, file_path, file_size, mime_type, description,
    expiry_date, reminder_id, created_by_id, created_at, updated_at
FROM document_vaults
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL
LIMIT 1;

-- name: CreateDocument :one
INSERT INTO document_vaults (
    household_id, title, category, file_path, file_size, mime_type, description,
    expiry_date, reminder_id, created_by_id, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, household_id, title, category, file_path, file_size, mime_type, description, expiry_date, reminder_id, created_by_id, created_at, updated_at;

-- name: SoftDeleteDocument :exec
UPDATE document_vaults
SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2;
