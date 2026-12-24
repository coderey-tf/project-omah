-- name: GetNotificationChannelsByProfile :many
SELECT id, profile_id, channel, address, is_active, linked_at, created_at, updated_at
FROM notification_channels
WHERE profile_id = $1;

-- name: FindChannelByLinkCodeHash :one
SELECT id, profile_id, channel, address, link_code_expires_at, is_active
FROM notification_channels
WHERE link_code_hash = $1 AND link_code_expires_at > CURRENT_TIMESTAMP
LIMIT 1;

-- name: LinkChannelAddress :one
UPDATE notification_channels
SET 
    address = $2,
    link_code_hash = NULL,
    link_code_expires_at = NULL,
    linked_at = CURRENT_TIMESTAMP,
    is_active = true,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING id, profile_id, channel, address, is_active, linked_at;

-- name: UnlinkChannel :exec
UPDATE notification_channels
SET 
    address = NULL,
    link_code_hash = NULL,
    link_code_expires_at = NULL,
    linked_at = NULL,
    is_active = false,
    updated_at = CURRENT_TIMESTAMP
WHERE profile_id = $1 AND channel = $2;

-- name: SetChannelLinkCode :one
INSERT INTO notification_channels (
    profile_id, channel, link_code_hash, link_code_expires_at, is_active, created_at, updated_at
)
VALUES ($1, $2, $3, $4, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT (profile_id, channel)
DO UPDATE SET 
    link_code_hash = EXCLUDED.link_code_hash,
    link_code_expires_at = EXCLUDED.link_code_expires_at,
    updated_at = CURRENT_TIMESTAMP
RETURNING id, profile_id, channel, link_code_hash, link_code_expires_at;

-- name: CheckNotificationSent :one
SELECT EXISTS (
    SELECT 1 FROM notification_logs
    WHERE profile_id = $1 
      AND channel = $2 
      AND entity_type = $3 
      AND entity_id = $4 
      AND due_date = $5 
      AND slot = $6 
      AND status = 'SENT'
);

-- name: LogNotification :one
INSERT INTO notification_logs (
    household_id, profile_id, channel, entity_type, entity_id, due_date, slot, status, attempts, last_error, sent_at, created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 1, $9, $10, CURRENT_TIMESTAMP)
ON CONFLICT (profile_id, channel, entity_type, entity_id, due_date, slot)
DO UPDATE SET 
    status = EXCLUDED.status,
    attempts = notification_logs.attempts + 1,
    last_error = EXCLUDED.last_error,
    sent_at = EXCLUDED.sent_at
RETURNING id, household_id, profile_id, channel, entity_type, entity_id, due_date, slot, status, attempts;
