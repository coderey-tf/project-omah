package handler

import (
	"context"
	"strings"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

type CreateShoppingItemRequest struct {
	Name     string `json:"name"`
	Quantity string `json:"quantity"`
}

// RegisterShoppingRoutes registers shopping list items endpoints.
func RegisterShoppingRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/shopping")

	// GET /shopping
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		ctx := context.Background()

		rows, err := q.Pool().Query(
			ctx,
			`SELECT 
				si.id, si.name, COALESCE(si.quantity, ''), si.checked, si.checked_by_id,
				COALESCE(p.display_name, '')
			FROM shopping_items si
			LEFT JOIN profiles p ON p.id = si.checked_by_id
			WHERE si.household_id = $1
			ORDER BY si.checked ASC, si.sort_order ASC, si.created_at DESC`,
			householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var items []fiber.Map
		for rows.Next() {
			var id, name, quantity, checkedByName string
			var isChecked bool
			var checkedByID *string
			if err := rows.Scan(&id, &name, &quantity, &isChecked, &checkedByID, &checkedByName); err == nil {
				items = append(items, fiber.Map{
					"id":            id,
					"name":          name,
					"quantity":      quantity,
					"isChecked":     isChecked,
					"checkedById":   checkedByID,
					"checkedByName": checkedByName,
				})
			}
		}

		return c.JSON(fiber.Map{"items": items})
	})

	// POST /shopping
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)

		var req CreateShoppingItemRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Item name is required"})
		}

		ctx := context.Background()

		// Get or create shopping list
		var listID string
		err := q.Pool().QueryRow(
			ctx,
			"SELECT id FROM shopping_lists WHERE household_id = $1 LIMIT 1",
			householdID,
		).Scan(&listID)

		if err != nil {
			_ = q.Pool().QueryRow(
				ctx,
				"INSERT INTO shopping_lists (household_id, name, created_at, updated_at) VALUES ($1, 'Daftar Belanja', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) RETURNING id",
				householdID,
			).Scan(&listID)
		}

		// Find highest sort_order
		var lastSort int
		_ = q.Pool().QueryRow(
			ctx,
			"SELECT COALESCE(MAX(sort_order), -1) FROM shopping_items WHERE list_id = $1",
			listID,
		).Scan(&lastSort)

		var newID string
		err = q.Pool().QueryRow(
			ctx,
			`INSERT INTO shopping_items (
				household_id, list_id, name, quantity, checked, sort_order, created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, false, $5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id`,
			householdID, listID, req.Name, req.Quantity, lastSort+1,
		).Scan(&newID)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "id": newID})
	})

	// PATCH /shopping/:id/toggle
	group.Patch("/:id/toggle", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		userID := GetUserID(c)
		itemID := c.Params("id")

		var body struct {
			IsChecked bool `json:"isChecked"`
		}
		_ = c.BodyParser(&body)

		var checkedByID *string
		if body.IsChecked {
			checkedByID = &userID
		}

		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			`UPDATE shopping_items 
			 SET checked = $1, 
			     checked_by_id = $2, 
			     checked_at = CASE WHEN $1 = true THEN CURRENT_TIMESTAMP ELSE NULL END, 
			     updated_at = CURRENT_TIMESTAMP 
			 WHERE id = $3 AND household_id = $4`,
			body.IsChecked, checkedByID, itemID, householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})

	// DELETE /shopping/:id
	group.Delete("/:id", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		itemID := c.Params("id")

		ctx := context.Background()
		_, err := q.Pool().Exec(ctx, "DELETE FROM shopping_items WHERE id = $1 AND household_id = $2", itemID, householdID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})

	// POST /shopping/clear-checked
	group.Post("/clear-checked", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)

		ctx := context.Background()
		_, err := q.Pool().Exec(ctx, "DELETE FROM shopping_items WHERE household_id = $1 AND checked = true", householdID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})
}
