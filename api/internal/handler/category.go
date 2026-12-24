package handler

import (
	"context"
	"strings"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

type CreateCategoryRequest struct {
	Name string `json:"name"`
	Kind string `json:"kind"` // EXPENSE, INCOME
	Icon string `json:"icon"`
}

// RegisterCategoryRoutes registers category management endpoints.
func RegisterCategoryRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/categories")

	// GET /categories
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		includeArchived := c.QueryBool("includeArchived", false)
		ctx := context.Background()

		rows, err := q.Pool().Query(
			ctx,
			`SELECT id, name, kind, COALESCE(icon, ''), is_archived
			 FROM categories
			 WHERE household_id = $1 AND ($2::BOOLEAN OR is_archived = false)
			 ORDER BY kind ASC, name ASC`,
			householdID, includeArchived,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var categories []fiber.Map
		for rows.Next() {
			var id, name, kind, icon string
			var isArchived bool
			if err := rows.Scan(&id, &name, &kind, &icon, &isArchived); err == nil {
				categories = append(categories, fiber.Map{
					"id":         id,
					"name":       name,
					"kind":       kind,
					"icon":       icon,
					"isArchived": isArchived,
				})
			}
		}

		return c.JSON(fiber.Map{"categories": categories})
	})

	// POST /categories
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)

		var req CreateCategoryRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Category name is required"})
		}
		if req.Kind != "INCOME" {
			req.Kind = "EXPENSE"
		}

		ctx := context.Background()
		var newID string
		var isArchived bool
		err := q.Pool().QueryRow(
			ctx,
			`INSERT INTO categories (household_id, name, kind, icon, is_archived, created_at, updated_at)
			 VALUES ($1, $2, $3, $4, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			 ON CONFLICT (household_id, kind, name)
			 DO UPDATE SET is_archived = false, icon = COALESCE(NULLIF(EXCLUDED.icon, ''), categories.icon), updated_at = CURRENT_TIMESTAMP
			 RETURNING id, is_archived`,
			householdID, req.Name, req.Kind, req.Icon,
		).Scan(&newID, &isArchived)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"success": true,
			"category": fiber.Map{
				"id":         newID,
				"name":       req.Name,
				"kind":       req.Kind,
				"icon":       req.Icon,
				"isArchived": isArchived,
			},
		})
	})

	// PATCH /categories/:id/archive
	group.Patch("/:id/archive", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		catID := c.Params("id")

		var body struct {
			IsArchived bool `json:"isArchived"`
		}
		_ = c.BodyParser(&body)

		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			"UPDATE categories SET is_archived = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2 AND household_id = $3",
			body.IsArchived, catID, householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})

	// DELETE /categories/:id (smart archive or hard delete)
	group.Delete("/:id", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		catID := c.Params("id")
		ctx := context.Background()

		// Count usage in transactions, budgets, or recurring bills
		var usageCount int64
		_ = q.Pool().QueryRow(
			ctx,
			`SELECT 
				(SELECT COUNT(*) FROM transactions WHERE category_id = $1 AND deleted_at IS NULL) +
				(SELECT COUNT(*) FROM budgets WHERE category_id = $1) +
				(SELECT COUNT(*) FROM recurring_bills WHERE category_id = $1 AND deleted_at IS NULL)`,
			catID,
		).Scan(&usageCount)

		if usageCount > 0 {
			// Archive to preserve transaction history
			_, err := q.Pool().Exec(
				ctx,
				"UPDATE categories SET is_archived = true, updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND household_id = $2",
				catID, householdID,
			)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		} else {
			// Hard delete if clean
			_, err := q.Pool().Exec(ctx, "DELETE FROM categories WHERE id = $1 AND household_id = $2", catID, householdID)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		}

		return c.JSON(fiber.Map{"success": true})
	})
}
