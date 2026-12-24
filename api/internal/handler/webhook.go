package handler

import (
	"context"
	"fmt"
	"strings"

	"omahku-api/internal/config"
	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type TelegramUpdate struct {
	UpdateID int `json:"update_id"`
	Message  *struct {
		MessageID int `json:"message_id"`
		Chat      struct {
			ID int64 `json:"id"`
		} `json:"chat"`
		Text string `json:"text"`
	} `json:"message"`
}

// RegisterWebhookRoutes registers Telegram and WhatsApp webhook handlers.
func RegisterWebhookRoutes(r fiber.Router, q *database.Queries, cfg *config.Config) {
	group := r.Group("/webhook")

	group.Post("/telegram", func(c *fiber.Ctx) error {
		// Verify Telegram webhook secret token if configured
		if cfg.TelegramWebhookSecret != "" {
			secretHeader := c.Get("x-telegram-bot-api-secret-token")
			if secretHeader != cfg.TelegramWebhookSecret {
				log.Warn().Msg("Telegram webhook: invalid secret header")
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"ok": false})
			}
		}

		var update TelegramUpdate
		if err := c.BodyParser(&update); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON"})
		}

		if update.Message == nil || update.Message.Text == "" {
			return c.JSON(fiber.Map{"ok": true})
		}

		chatID := fmt.Sprintf("%d", update.Message.Chat.ID)
		text := strings.TrimSpace(update.Message.Text)

		// Check if linking code (/start <CODE> or 6-char hex)
		var linkCode string
		if strings.HasPrefix(text, "/start") {
			parts := strings.Split(text, " ")
			if len(parts) > 1 && strings.TrimSpace(parts[1]) != "" {
				linkCode = strings.ToUpper(strings.TrimSpace(parts[1]))
			}
		} else if len(text) == 6 {
			linkCode = strings.ToUpper(text)
		}

		if linkCode != "" && q.Pool() != nil {
			ctx := context.Background()
			res, err := q.Pool().Exec(
				ctx,
				`UPDATE notification_channels
				 SET address = $1, link_code_hash = NULL, link_code_expires_at = NULL, linked_at = CURRENT_TIMESTAMP, is_active = true, updated_at = CURRENT_TIMESTAMP
				 WHERE channel = 'TELEGRAM' AND link_code_hash = $2 AND link_code_expires_at > CURRENT_TIMESTAMP`,
				chatID, linkCode,
			)

			if err == nil && res.RowsAffected() > 0 {
				log.Info().Str("chatId", chatID).Msg("Telegram channel linked successfully")
			}
		}

		return c.JSON(fiber.Map{"ok": true})
	})

	group.Post("/whatsapp", func(c *fiber.Ctx) error {
		// WAHA webhook handler
		return c.JSON(fiber.Map{"ok": true})
	})
}
