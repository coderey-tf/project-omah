package handler

import (
	"context"
	"strings"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type CreateWalletRequest struct {
	Name           string `json:"name"`
	Type           string `json:"type"` // CASH, BANK, EWALLET, OTHER
	OpeningBalance int64  `json:"openingBalance"`
}

// RegisterWalletRoutes registers wallet CRUD endpoints.
func RegisterWalletRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/wallets")

	// GET /wallets
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		ctx := context.Background()

		rows, err := q.Pool().Query(
			ctx,
			`SELECT 
				w.id, w.name, w.type, w.opening_balance,
				(
					w.opening_balance +
					COALESCE(SUM(CASE WHEN t.type = 'INCOME' AND t.wallet_id = w.id THEN t.amount ELSE 0 END), 0) -
					COALESCE(SUM(CASE WHEN t.type = 'EXPENSE' AND t.wallet_id = w.id THEN t.amount ELSE 0 END), 0) +
					COALESCE(SUM(CASE WHEN t.type = 'TRANSFER' AND t.to_wallet_id = w.id THEN t.amount ELSE 0 END), 0) -
					COALESCE(SUM(CASE WHEN t.type = 'TRANSFER' AND t.wallet_id = w.id THEN t.amount ELSE 0 END), 0)
				)::BIGINT AS current_balance
			FROM wallets w
			LEFT JOIN transactions t ON (t.wallet_id = w.id OR t.to_wallet_id = w.id) AND t.deleted_at IS NULL
			WHERE w.household_id = $1 AND w.deleted_at IS NULL
			GROUP BY w.id, w.name, w.type, w.opening_balance
			ORDER BY w.name ASC`,
			householdID,
		)
		if err != nil {
			log.Error().Err(err).Str("householdId", householdID).Msg("Failed to query wallets")
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		wallets := make([]fiber.Map, 0)
		for rows.Next() {
			var id, name, walletType string
			var openingBalance, currentBalance int64
			if err := rows.Scan(&id, &name, &walletType, &openingBalance, &currentBalance); err == nil {
				wallets = append(wallets, fiber.Map{
					"id":             id,
					"name":           name,
					"type":           walletType,
					"openingBalance": openingBalance,
					"balance":        currentBalance,
				})
			}
		}

		return c.JSON(fiber.Map{"wallets": wallets})
	})

	// POST /wallets
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)

		var req CreateWalletRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Nama dompet atau rekening wajib diisi"})
		}
		if req.Type == "" {
			req.Type = "BANK"
		}
		if req.OpeningBalance < 0 {
			req.OpeningBalance = 0
		}

		ctx := context.Background()
		var newID string
		err := q.Pool().QueryRow(
			ctx,
			`INSERT INTO wallets (household_id, name, type, opening_balance, created_at, updated_at)
			 VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			 RETURNING id`,
			householdID, req.Name, req.Type, req.OpeningBalance,
		).Scan(&newID)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"success": true,
			"wallet": fiber.Map{
				"id":      newID,
				"name":    req.Name,
				"type":    req.Type,
				"balance": req.OpeningBalance,
			},
		})
	})

	// DELETE /wallets/:id
	group.Delete("/:id", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		walletID := c.Params("id")
		ctx := context.Background()

		// Check transaction count
		var count int64
		_ = q.Pool().QueryRow(
			ctx,
			"SELECT COUNT(*) FROM transactions WHERE (wallet_id = $1 OR to_wallet_id = $1) AND deleted_at IS NULL",
			walletID,
		).Scan(&count)

		if count > 0 {
			// Soft delete
			_, err := q.Pool().Exec(
				ctx,
				"UPDATE wallets SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND household_id = $2",
				walletID, householdID,
			)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		} else {
			// Hard delete
			_, err := q.Pool().Exec(ctx, "DELETE FROM wallets WHERE id = $1 AND household_id = $2", walletID, householdID)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		}

		return c.JSON(fiber.Map{"success": true})
	})
}
