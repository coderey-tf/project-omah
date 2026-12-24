package handler

import (
	"context"
	"strings"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

type CreateBillRequest struct {
	Name             string  `json:"name"`
	Amount           int64   `json:"amount"`
	Period           string  `json:"period"` // MONTHLY, YEARLY
	DueDay           int     `json:"dueDay"`
	DueMonth         *int    `json:"dueMonth"`
	RemindDaysBefore []int32 `json:"remindDaysBefore"`
	CategoryID       *string `json:"categoryId"`
}

// RegisterBillRoutes registers recurring bill management endpoints.
func RegisterBillRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/bills")

	// GET /bills
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		ctx := context.Background()

		rows, err := q.Pool().Query(
			ctx,
			`SELECT 
				b.id, b.name, b.amount, b.period, b.due_day, b.due_month,
				b.last_paid_due_date, b.category_id, COALESCE(c.name, '')
			FROM recurring_bills b
			LEFT JOIN categories c ON c.id = b.category_id
			WHERE b.household_id = $1 AND b.deleted_at IS NULL
			ORDER BY b.due_day ASC`,
			householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var bills []fiber.Map
		for rows.Next() {
			var id, name, period, categoryName string
			var amount int64
			var dueDay int
			var dueMonth *int
			var lastPaid *time.Time
			var categoryID *string

			if err := rows.Scan(&id, &name, &amount, &period, &dueDay, &dueMonth, &lastPaid, &categoryID, &categoryName); err == nil {
				var lastPaidStr *string
				if lastPaid != nil {
					s := lastPaid.Format("2006-01-02")
					lastPaidStr = &s
				}
				bills = append(bills, fiber.Map{
					"id":              id,
					"name":            name,
					"amount":          amount,
					"period":          period,
					"dueDay":          dueDay,
					"dueMonth":        dueMonth,
					"lastPaidDueDate": lastPaidStr,
					"categoryId":      categoryID,
					"categoryName":    categoryName,
				})
			}
		}

		return c.JSON(fiber.Map{"bills": bills})
	})

	// POST /bills
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)

		var req CreateBillRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Nama tagihan wajib diisi"})
		}
		if req.Amount <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Nominal tagihan harus lebih dari 0"})
		}
		if req.Period == "" {
			req.Period = "MONTHLY"
		}
		if req.DueDay < 1 || req.DueDay > 31 {
			req.DueDay = 1
		}
		if len(req.RemindDaysBefore) == 0 {
			req.RemindDaysBefore = []int32{3, 0}
		}

		ctx := context.Background()
		var newID string
		err := q.Pool().QueryRow(
			ctx,
			`INSERT INTO recurring_bills (
				household_id, name, amount, period, due_day, due_month, remind_days_before, category_id,
				created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id`,
			householdID, req.Name, req.Amount, req.Period, req.DueDay, req.DueMonth, req.RemindDaysBefore, req.CategoryID,
		).Scan(&newID)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "id": newID})
	})

	// PATCH /bills/:id/pay
	group.Patch("/:id/pay", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		billID := c.Params("id")

		today := time.Now()
		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			"UPDATE recurring_bills SET last_paid_due_date = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2 AND household_id = $3",
			today, billID, householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})

	// DELETE /bills/:id
	group.Delete("/:id", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		billID := c.Params("id")

		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			"UPDATE recurring_bills SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND household_id = $2",
			billID, householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})
}
