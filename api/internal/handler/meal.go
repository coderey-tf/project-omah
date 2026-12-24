package handler

import (
	"context"
	"strings"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

type UpsertMealRequest struct {
	PlanDate  string  `json:"planDate"` // YYYY-MM-DD
	Slot      string  `json:"slot"`     // BREAKFAST, LUNCH, DINNER, SNACK
	DishName  string  `json:"dishName"`
	RecipeURL *string `json:"recipeUrl"`
	Notes     *string `json:"notes"`
}

// RegisterMealRoutes registers meal planner endpoints.
func RegisterMealRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/meals")

	// GET /meals
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		startDateStr := c.Query("startDate")
		endDateStr := c.Query("endDate")

		now := time.Now()
		startDate := now.AddDate(0, 0, -int(now.Weekday()))
		endDate := startDate.AddDate(0, 0, 7)

		if d, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = d
		}
		if d, err := time.Parse("2006-01-02", endDateStr); err == nil {
			endDate = d
		}

		ctx := context.Background()
		rows, err := q.Pool().Query(
			ctx,
			`SELECT id, plan_date, slot, dish_name, recipe_url, notes, is_cooked
			 FROM meal_plans
			 WHERE household_id = $1 AND plan_date >= $2 AND plan_date <= $3
			 ORDER BY plan_date ASC, slot ASC`,
			householdID, startDate, endDate,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var meals []fiber.Map
		for rows.Next() {
			var id, slot, dishName string
			var recipeURL, notes *string
			var planDate time.Time
			var isCooked bool

			if err := rows.Scan(&id, &planDate, &slot, &dishName, &recipeURL, &notes, &isCooked); err == nil {
				meals = append(meals, fiber.Map{
					"id":        id,
					"planDate":  planDate.Format("2006-01-02"),
					"slot":      slot,
					"dishName":  dishName,
					"recipeUrl": recipeURL,
					"notes":     notes,
					"isCooked":  isCooked,
				})
			}
		}

		return c.JSON(fiber.Map{"meals": meals})
	})

	// POST /meals
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)

		var req UpsertMealRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		req.DishName = strings.TrimSpace(req.DishName)
		if req.DishName == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Nama menu wajib diisi"})
		}
		if req.Slot == "" {
			req.Slot = "DINNER"
		}

		planDate, err := time.Parse("2006-01-02", req.PlanDate)
		if err != nil {
			planDate = time.Now()
		}

		ctx := context.Background()
		var newID string
		err = q.Pool().QueryRow(
			ctx,
			`INSERT INTO meal_plans (
				household_id, plan_date, slot, dish_name, recipe_url, notes, is_cooked,
				created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (household_id, plan_date, slot)
			DO UPDATE SET 
				dish_name = EXCLUDED.dish_name,
				recipe_url = EXCLUDED.recipe_url,
				notes = EXCLUDED.notes,
				updated_at = CURRENT_TIMESTAMP
			RETURNING id`,
			householdID, planDate, req.Slot, req.DishName, req.RecipeURL, req.Notes,
		).Scan(&newID)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "id": newID})
	})

	// PATCH /meals/:id/cooked
	group.Patch("/:id/cooked", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		mealID := c.Params("id")

		var body struct {
			IsCooked bool `json:"isCooked"`
		}
		_ = c.BodyParser(&body)

		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			"UPDATE meal_plans SET is_cooked = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2 AND household_id = $3",
			body.IsCooked, mealID, householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})

	// DELETE /meals/:id
	group.Delete("/:id", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		mealID := c.Params("id")

		ctx := context.Background()
		_, err := q.Pool().Exec(ctx, "DELETE FROM meal_plans WHERE id = $1 AND household_id = $2", mealID, householdID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})
}
