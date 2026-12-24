package handler

import (
	"context"
	"strings"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

type CreateTaskRequest struct {
	Title      string  `json:"title"`
	Recurrence string  `json:"recurrence"` // NONE, DAILY, WEEKLY, MONTHLY, YEARLY
	DueDate    *string `json:"dueDate"`    // YYYY-MM-DD
	AssigneeID *string `json:"assigneeId"`
}

// RegisterTaskRoutes registers task management endpoints.
func RegisterTaskRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/tasks")

	// GET /tasks
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		ctx := context.Background()

		rows, err := q.Pool().Query(
			ctx,
			`SELECT 
				t.id, t.title, t.recurrence, t.due_date, (t.done_at IS NOT NULL) AS is_completed,
				t.assignee_id, COALESCE(p.display_name, '')
			FROM tasks t
			LEFT JOIN profiles p ON p.id = t.assignee_id
			WHERE t.household_id = $1
			ORDER BY (t.done_at IS NOT NULL) ASC, t.due_date ASC NULLS LAST`,
			householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var tasks []fiber.Map
		for rows.Next() {
			var id, title, recurrence, assigneeName string
			var dueDate *time.Time
			var isCompleted bool
			var assigneeID *string

			if err := rows.Scan(&id, &title, &recurrence, &dueDate, &isCompleted, &assigneeID, &assigneeName); err == nil {
				var dueDateStr *string
				if dueDate != nil {
					s := dueDate.Format("2006-01-02")
					dueDateStr = &s
				}
				tasks = append(tasks, fiber.Map{
					"id":           id,
					"title":        title,
					"recurrence":   recurrence,
					"dueDate":      dueDateStr,
					"isCompleted":  isCompleted,
					"assigneeId":   assigneeID,
					"assigneeName": assigneeName,
				})
			}
		}

		return c.JSON(fiber.Map{"tasks": tasks})
	})

	// POST /tasks
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)

		var req CreateTaskRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		req.Title = strings.TrimSpace(req.Title)
		if req.Title == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Judul tugas wajib diisi"})
		}
		if req.Recurrence == "" {
			req.Recurrence = "NONE"
		}

		var dueDate *time.Time
		if req.DueDate != nil && *req.DueDate != "" {
			if d, err := time.Parse("2006-01-02", *req.DueDate); err == nil {
				dueDate = &d
			}
		}

		ctx := context.Background()
		var newID string
		err := q.Pool().QueryRow(
			ctx,
			`INSERT INTO tasks (
				household_id, title, recurrence, due_date, assignee_id,
				created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id`,
			householdID, req.Title, req.Recurrence, dueDate, req.AssigneeID,
		).Scan(&newID)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "id": newID})
	})

	// PATCH /tasks/:id/toggle
	group.Patch("/:id/toggle", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		taskID := c.Params("id")

		var body struct {
			IsCompleted bool `json:"isCompleted"`
		}
		_ = c.BodyParser(&body)

		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			`UPDATE tasks 
			 SET done_at = CASE WHEN $1 = true THEN CURRENT_TIMESTAMP ELSE NULL END, 
			     updated_at = CURRENT_TIMESTAMP 
			 WHERE id = $2 AND household_id = $3`,
			body.IsCompleted, taskID, householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})

	// DELETE /tasks/:id
	group.Delete("/:id", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		taskID := c.Params("id")

		ctx := context.Background()
		_, err := q.Pool().Exec(ctx, "DELETE FROM tasks WHERE id = $1 AND household_id = $2", taskID, householdID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})
}
