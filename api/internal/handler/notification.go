package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

// RegisterNotificationRoutes registers notification channel preferences and linking endpoints.
func RegisterNotificationRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/notifications")

	// GET /notifications/channels
	group.Get("/channels", func(c *fiber.Ctx) error {
		userID := GetUserID(c)
		ctx := context.Background()

		rows, err := q.Pool().Query(
			ctx,
			"SELECT id, channel, COALESCE(address, ''), is_active, linked_at FROM notification_channels WHERE profile_id = $1",
			userID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var channels []fiber.Map
		for rows.Next() {
			var id, channel, address string
			var isActive bool
			var linkedAt *time.Time
			if err := rows.Scan(&id, &channel, &address, &isActive, &linkedAt); err == nil {
				channels = append(channels, fiber.Map{
					"id":       id,
					"channel":  channel,
					"address":  address,
					"isActive": isActive,
					"linkedAt": linkedAt,
				})
			}
		}

		return c.JSON(fiber.Map{"channels": channels})
	})

	// POST /notifications/channels/code
	group.Post("/channels/code", func(c *fiber.Ctx) error {
		userID := GetUserID(c)

		var body struct {
			Channel string `json:"channel"` // TELEGRAM, WHATSAPP
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		channel := strings.ToUpper(strings.TrimSpace(body.Channel))
		if channel != "WHATSAPP" {
			channel = "TELEGRAM"
		}

		// Generate random 6-character code
		bytes := make([]byte, 3)
		_, _ = rand.Read(bytes)
		code := strings.ToUpper(hex.EncodeToString(bytes))
		expiresAt := time.Now().Add(10 * time.Minute)

		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			`INSERT INTO notification_channels (
				profile_id, channel, link_code_hash, link_code_expires_at, is_active, created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			ON CONFLICT (profile_id, channel)
			DO UPDATE SET 
				link_code_hash = EXCLUDED.link_code_hash,
				link_code_expires_at = EXCLUDED.link_code_expires_at,
				updated_at = CURRENT_TIMESTAMP`,
			userID, channel, code, expiresAt,
		)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"code":      code,
			"expiresAt": expiresAt.Format(time.RFC3339),
		})
	})

	// POST /notifications/channels/unlink
	group.Post("/channels/unlink", func(c *fiber.Ctx) error {
		userID := GetUserID(c)

		var body struct {
			Channel string `json:"channel"`
		}
		_ = c.BodyParser(&body)
		channel := strings.ToUpper(strings.TrimSpace(body.Channel))

		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			`UPDATE notification_channels
			 SET address = NULL, link_code_hash = NULL, link_code_expires_at = NULL, linked_at = NULL, is_active = false, updated_at = CURRENT_TIMESTAMP
			 WHERE profile_id = $1 AND channel = $2`,
			userID, channel,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})
}
