package handler

import (
	"context"
	"strings"
	"time"

	"omahku-api/internal/config"
	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

// RegisterCronRoutes registers the cron automation endpoints.
func RegisterCronRoutes(r fiber.Router, q *database.Queries, cfg *config.Config) {
	group := r.Group("/cron")

	group.Get("/daily", func(c *fiber.Ctx) error {
		// 1. Verify cron secret if configured
		if cfg.CronSecret != "" {
			authHeader := c.Get("Authorization")
			secretQuery := c.Query("secret")
			token := strings.TrimPrefix(authHeader, "Bearer ")
			if token == "" {
				token = secretQuery
			}

			if token != cfg.CronSecret {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "Unauthorized cron execution",
				})
			}
		}

		ctx := context.Background()

		// 2. Database keepalive for Supabase free tier
		var ping int
		if err := q.Pool().QueryRow(ctx, "SELECT 1").Scan(&ping); err != nil {
			log.Error().Err(err).Msg("Cron keepalive ping failed")
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Database ping failed",
			})
		}

		log.Info().Time("now", time.Now()).Msg("Daily cron executed successfully")

		return c.JSON(fiber.Map{
			"ok":        true,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"keepalive": "ok",
		})
	})
}
