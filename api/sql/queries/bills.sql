-- name: ListBillsByHousehold :many
SELECT 
    b.id,
    b.household_id,
    b.name,
    b.amount,
    b.period,
    b.due_day,
    b.due_month,
    b.remind_days_before,
    b.last_paid_due_date,
    b.category_id,
    c.name AS category_name,
    b.created_at,
    b.updated_at
FROM recurring_bills b
LEFT JOIN categories c ON c.id = b.category_id
WHERE b.household_id = $1 AND b.deleted_at IS NULL
ORDER BY b.due_day ASC;

-- name: GetBillByID :one
SELECT 
    b.id,
    b.household_id,
    b.name,
    b.amount,
    b.period,
    b.due_day,
    b.due_month,
    b.remind_days_before,
    b.last_paid_due_date,
    b.category_id,
    b.created_at,
    b.updated_at
FROM recurring_bills b
WHERE b.id = $1 AND b.household_id = $2 AND b.deleted_at IS NULL
LIMIT 1;

-- name: CreateBill :one
INSERT INTO recurring_bills (
    household_id, name, amount, period, due_day, due_month, remind_days_before, category_id,
    created_at, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, household_id, name, amount, period, due_day, due_month, remind_days_before, last_paid_due_date, category_id, created_at, updated_at;

-- name: UpdateBill :one
UPDATE recurring_bills
SET 
    name = $3,
    amount = $4,
    period = $5,
    due_day = $6,
    due_month = $7,
    remind_days_before = $8,
    category_id = $9,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2 AND deleted_at IS NULL
RETURNING id, household_id, name, amount, period, due_day, due_month, remind_days_before, last_paid_due_date, category_id, created_at, updated_at;

-- name: MarkBillPaid :exec
UPDATE recurring_bills
SET last_paid_due_date = $3, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2;

-- name: SoftDeleteBill :exec
UPDATE recurring_bills
SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
WHERE id = $1 AND household_id = $2;
