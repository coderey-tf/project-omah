package handler

import (
	"context"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

type UpsertBudgetRequest struct {
	CategoryID    string `json:"categoryId"`
	LimitAmount   int64  `json:"limitAmount"`
	EffectiveFrom string `json:"effectiveFrom"` // YYYY-MM-DD
}

// RegisterBudgetRoutes registers budget management endpoints.
func RegisterBudgetRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/budgets")

	// GET /budgets
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		ctx := context.Background()

		now := time.Now()
		startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)

		rows, err := q.Pool().Query(
			ctx,
			`SELECT 
				b.id, b.category_id, c.name, COALESCE(c.icon, ''), b.limit_amount,
				COALESCE(spent.total_spent, 0)::BIGINT AS spent_amount
			FROM budgets b
			JOIN categories c ON c.id = b.category_id
			LEFT JOIN (
				SELECT category_id, SUM(amount) AS total_spent
				FROM transactions
				WHERE type = 'EXPENSE' AND deleted_at IS NULL AND occurred_on >= $2
				GROUP BY category_id
			) spent ON spent.category_id = b.category_id
			WHERE b.household_id = $1
			ORDER BY c.name ASC`,
			householdID, startOfMonth,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var budgets []fiber.Map
		for rows.Next() {
			var id, catID, catName, catIcon string
			var limitAmount, spentAmount int64
			if err := rows.Scan(&id, &catID, &catName, &catIcon, &limitAmount, &spentAmount); err == nil {
				budgets = append(budgets, fiber.Map{
					"id":           id,
					"categoryId":   catID,
					"categoryName": catName,
					"categoryIcon": catIcon,
					"limitAmount":  limitAmount,
					"spentAmount":  spentAmount,
				})
			}
		}

		return c.JSON(fiber.Map{"budgets": budgets})
	})

	// POST /budgets
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)

		var req UpsertBudgetRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		if req.CategoryID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Category is required"})
		}
		if req.LimitAmount < 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Limit amount cannot be negative"})
		}

		effDate, err := time.Parse("2006-01-02", req.EffectiveFrom)
		if err != nil {
			effDate = time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.UTC)
		}

		ctx := context.Background()
		var newID string
		err = q.Pool().QueryRow(
			ctx,
			`INSERT INTO budgets (household_id, category_id, limit_amount, effective_from, created_at, updated_at)
			 VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			 ON CONFLICT (category_id, effective_from)
			 DO UPDATE SET limit_amount = EXCLUDED.limit_amount, updated_at = CURRENT_TIMESTAMP
			 RETURNING id`,
			householdID, req.CategoryID, req.LimitAmount, effDate,
		).Scan(&newID)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true, "id": newID})
	})
}
