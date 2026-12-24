package handler

import (
	"context"
	"strings"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

type CreateReminderRequest struct {
	Title            string  `json:"title"`
	EventDate        string  `json:"eventDate"` // YYYY-MM-DD
	Recurrence       string  `json:"recurrence"`
	RemindDaysBefore []int32 `json:"remindDaysBefore"`
}

// RegisterReminderRoutes registers reminder endpoints.
func RegisterReminderRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/reminders")

	// GET /reminders
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		ctx := context.Background()

		rows, err := q.Pool().Query(
			ctx,
			`SELECT id, title, event_date, recurrence, remind_days_before
			 FROM reminders
			 WHERE household_id = $1
			 ORDER BY event_date ASC`,
			householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var reminders []fiber.Map
		for rows.Next() {
			var id, title, recurrence string
			var eventDate time.Time
			var remindDays []int32
			if err := rows.Scan(&id, &title, &eventDate, &recurrence, &remindDays); err == nil {
				reminders = append(reminders, fiber.Map{
					"id":               id,
					"title":            title,
					"eventDate":        eventDate.Format("2006-01-02"),
					"recurrence":       recurrence,
					"remindDaysBefore": remindDays,
				})
			}
		}

		return c.JSON(fiber.Map{"reminders": reminders})
	})

	// POST /reminders
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)

		var req CreateReminderRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		req.Title = strings.TrimSpace(req.Title)
		if req.Title == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Judul pengingat wajib diisi"})
		}
		if req.Recurrence == "" {
			req.Recurrence = "NONE"
		}
		if len(req.RemindDaysBefore) == 0 {
			req.RemindDaysBefore = []int32{3, 0}
		}

		eventDate, err := time.Parse("2006-01-02", req.EventDate)
		if err != nil {
			eventDate = time.Now()
		}

		ctx := context.Background()
		var newID string
		err = q.Pool().QueryRow(
			ctx,
			`INSERT INTO reminders (
				household_id, title, event_date, recurrence, remind_days_before,
				created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id`,
			householdID, req.Title, eventDate, req.Recurrence, req.RemindDaysBefore,
		).Scan(&newID)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "id": newID})
	})

	// DELETE /reminders/:id
	group.Delete("/:id", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		remID := c.Params("id")

		ctx := context.Background()
		_, err := q.Pool().Exec(ctx, "DELETE FROM reminders WHERE id = $1 AND household_id = $2", remID, householdID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})
}
