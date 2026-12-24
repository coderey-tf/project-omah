package handler

import (
	"context"
	"strings"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type CreateTransactionRequest struct {
	Type        string `json:"type"` // EXPENSE, INCOME, TRANSFER
	Amount      int64  `json:"amount"`
	CategoryID  *string `json:"categoryId"`
	WalletID    string `json:"walletId"`
	ToWalletID  *string `json:"toWalletId"`
	OccurredOn  string `json:"occurredOn"` // YYYY-MM-DD
	Note        string `json:"note"`
}

// RegisterTransactionRoutes registers endpoints for managing transactions.
func RegisterTransactionRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/transactions")

	// GET /transactions
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		txType := c.Query("type")
		walletID := c.Query("walletId")
		categoryID := c.Query("categoryId")

		ctx := context.Background()

		query := `
			SELECT 
				t.id, t.type, t.amount, t.category_id, COALESCE(c.name, ''), COALESCE(c.icon, ''),
				t.wallet_id, COALESCE(w.name, ''), t.to_wallet_id, COALESCE(tw.name, ''),
				t.occurred_on, COALESCE(t.note, ''), t.created_at
			FROM transactions t
			LEFT JOIN categories c ON c.id = t.category_id
			LEFT JOIN wallets w ON w.id = t.wallet_id
			LEFT JOIN wallets tw ON tw.id = t.to_wallet_id
			WHERE t.household_id = $1 AND t.deleted_at IS NULL
		`
		args := []any{householdID}
		argIdx := 2

		if txType != "" && txType != "ALL" {
			query += fmtArg(" AND t.type = $%d", argIdx)
			args = append(args, txType)
			argIdx++
		}
		if walletID != "" && walletID != "ALL" {
			query += fmtArg(" AND (t.wallet_id = $%d OR t.to_wallet_id = $%d)", argIdx, argIdx)
			args = append(args, walletID)
			argIdx++
		}
		if categoryID != "" && categoryID != "ALL" {
			query += fmtArg(" AND t.category_id = $%d", argIdx)
			args = append(args, categoryID)
			argIdx++
		}

		query += " ORDER BY t.occurred_on DESC, t.created_at DESC LIMIT 100"

		rows, err := q.Pool().Query(ctx, query, args...)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var transactions []fiber.Map
		for rows.Next() {
			var id, txType, categoryName, categoryIcon, walletName, toWalletName, note string
			var categoryID, toWalletID *string
			var walletID string
			var amount int64
			var occurredOn, createdAt time.Time

			if err := rows.Scan(
				&id, &txType, &amount, &categoryID, &categoryName, &categoryIcon,
				&walletID, &walletName, &toWalletID, &toWalletName,
				&occurredOn, &note, &createdAt,
			); err == nil {
				transactions = append(transactions, fiber.Map{
					"id":           id,
					"type":         txType,
					"amount":       amount,
					"categoryId":   categoryID,
					"categoryName": categoryName,
					"categoryIcon": categoryIcon,
					"walletId":     walletID,
					"walletName":   walletName,
					"toWalletId":   toWalletID,
					"toWalletName": toWalletName,
					"occurredOn":   occurredOn.Format("2006-01-02"),
					"note":         note,
					"createdAt":    createdAt,
				})
			}
		}

		return c.JSON(fiber.Map{"transactions": transactions})
	})

	// POST /transactions
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		userID := GetUserID(c)

		var req CreateTransactionRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}

		if req.Amount <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Amount must be greater than 0"})
		}
		if strings.TrimSpace(req.WalletID) == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Wallet is required"})
		}

		ctx := context.Background()

		// 1. Ensure authorID maps to a valid profile in this household
		var authorID string
		_ = q.Pool().QueryRow(
			ctx,
			"SELECT id FROM profiles WHERE id = $1 AND household_id = $2 LIMIT 1",
			userID, householdID,
		).Scan(&authorID)
		if authorID == "" {
			_ = q.Pool().QueryRow(
				ctx,
				"SELECT id FROM profiles WHERE household_id = $1 ORDER BY created_at ASC LIMIT 1",
				householdID,
			).Scan(&authorID)
		}
		if authorID == "" {
			authorID = userID
		}

		// 2. Normalize category_id and to_wallet_id according to transactions_type_shape_chk constraint:
		// - If TRANSFER: to_wallet_id is required, category_id must be NULL
		// - If non-TRANSFER: category_id is required, to_wallet_id must be NULL
		var categoryID *string
		var toWalletID *string

		if req.Type == "TRANSFER" {
			if req.ToWalletID != nil && strings.TrimSpace(*req.ToWalletID) != "" {
				trimmed := strings.TrimSpace(*req.ToWalletID)
				toWalletID = &trimmed
			}
			if toWalletID == nil || *toWalletID == req.WalletID {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error": "Dompet tujuan yang berbeda wajib dipilih untuk transfer saldo",
				})
			}
			categoryID = nil
		} else {
			if req.CategoryID != nil && strings.TrimSpace(*req.CategoryID) != "" {
				trimmed := strings.TrimSpace(*req.CategoryID)
				categoryID = &trimmed
			} else {
				// Fallback to first active category matching type
				var fallbackCatID string
				_ = q.Pool().QueryRow(
					ctx,
					"SELECT id FROM categories WHERE household_id = $1 AND kind = $2 AND is_archived = false LIMIT 1",
					householdID, req.Type,
				).Scan(&fallbackCatID)
				if fallbackCatID != "" {
					categoryID = &fallbackCatID
				}
			}
			toWalletID = nil
		}

		// 3. Parse occurredOn supporting both "YYYY-MM-DD" and ISO 8601 timestamps
		var occurredDate time.Time
		if strings.TrimSpace(req.OccurredOn) != "" {
			trimmedDate := strings.TrimSpace(req.OccurredOn)
			if t, err := time.Parse("2006-01-02", strings.Split(trimmedDate, "T")[0]); err == nil {
				occurredDate = t
			} else if t, err := time.Parse(time.RFC3339, trimmedDate); err == nil {
				occurredDate = t
			} else {
				occurredDate = time.Now()
			}
		} else {
			occurredDate = time.Now()
		}

		var newID string
		err := q.Pool().QueryRow(
			ctx,
			`INSERT INTO transactions (
				household_id, type, amount, category_id, wallet_id, to_wallet_id,
				occurred_on, note, created_by_id, created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id`,
			householdID, req.Type, req.Amount, categoryID, req.WalletID, toWalletID,
			occurredDate, strings.TrimSpace(req.Note), authorID,
		).Scan(&newID)

		if err != nil {
			log.Error().Err(err).
				Str("householdId", householdID).
				Str("authorId", authorID).
				Str("type", req.Type).
				Int64("amount", req.Amount).
				Str("walletId", req.WalletID).
				Interface("categoryId", categoryID).
				Interface("toWalletId", toWalletID).
				Msg("Failed to insert transaction")
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"success": true,
			"id":      newID,
		})
	})

	// DELETE /transactions/:id
	group.Delete("/:id", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		txID := c.Params("id")

		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			"UPDATE transactions SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND household_id = $2",
			txID, householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})
}

