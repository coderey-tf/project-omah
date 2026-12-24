package handler

import (
	"context"
	"strings"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

type CreateSavingsRequest struct {
	Name         string  `json:"name"`
	TargetAmount int64   `json:"targetAmount"`
	SavedAmount  int64   `json:"savedAmount"`
	Deadline     *string `json:"deadline"` // YYYY-MM-DD
}

// RegisterSavingsRoutes registers savings goal endpoints.
func RegisterSavingsRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/savings")

	// GET /savings
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		ctx := context.Background()

		rows, err := q.Pool().Query(
			ctx,
			`SELECT id, name, target_amount, saved_amount, deadline
			 FROM savings_goals
			 WHERE household_id = $1 AND deleted_at IS NULL
			 ORDER BY deadline ASC NULLS LAST`,
			householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var goals []fiber.Map
		for rows.Next() {
			var id, name string
			var targetAmount, savedAmount int64
			var deadline *time.Time
			if err := rows.Scan(&id, &name, &targetAmount, &savedAmount, &deadline); err == nil {
				var deadlineStr *string
				if deadline != nil {
					s := deadline.Format("2006-01-02")
					deadlineStr = &s
				}
				goals = append(goals, fiber.Map{
					"id":           id,
					"name":         name,
					"targetAmount": targetAmount,
					"savedAmount":  savedAmount,
					"deadline":     deadlineStr,
				})
			}
		}

		return c.JSON(fiber.Map{"savingsGoals": goals})
	})

	// POST /savings
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)

		var req CreateSavingsRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Nama target tabungan wajib diisi"})
		}
		if req.TargetAmount <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Target nominal harus lebih dari 0"})
		}

		var deadlineDate *time.Time
		if req.Deadline != nil && *req.Deadline != "" {
			if d, err := time.Parse("2006-01-02", *req.Deadline); err == nil {
				deadlineDate = &d
			}
		}

		ctx := context.Background()
		var newID string
		err := q.Pool().QueryRow(
			ctx,
			`INSERT INTO savings_goals (household_id, name, target_amount, saved_amount, deadline, created_at, updated_at)
			 VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			 RETURNING id`,
			householdID, req.Name, req.TargetAmount, req.SavedAmount, deadlineDate,
		).Scan(&newID)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "id": newID})
	})

	// PATCH /savings/:id/deposit
	group.Patch("/:id/deposit", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		goalID := c.Params("id")

		var body struct {
			Amount      *int64 `json:"amount"`
			SavedAmount *int64 `json:"savedAmount"`
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON"})
		}

		ctx := context.Background()
		var err error
		if body.SavedAmount != nil {
			_, err = q.Pool().Exec(
				ctx,
				"UPDATE savings_goals SET saved_amount = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2 AND household_id = $3 AND deleted_at IS NULL",
				*body.SavedAmount, goalID, householdID,
			)
		} else if body.Amount != nil {
			_, err = q.Pool().Exec(
				ctx,
				"UPDATE savings_goals SET saved_amount = saved_amount + $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2 AND household_id = $3 AND deleted_at IS NULL",
				*body.Amount, goalID, householdID,
			)
		} else {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Amount or savedAmount is required"})
		}

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})

	// DELETE /savings/:id
	group.Delete("/:id", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		goalID := c.Params("id")

		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			"UPDATE savings_goals SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND household_id = $2",
			goalID, householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})
}
