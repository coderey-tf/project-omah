package handler

import (
	"context"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

// RegisterDashboardRoutes registers dashboard aggregation routes.
func RegisterDashboardRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/dashboard")

	group.Get("/summary", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		if householdID == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}

		ctx := context.Background()

		// 1. Calculate total balance across all wallets
		var totalBalance int64
		err := q.Pool().QueryRow(
			ctx,
			`SELECT COALESCE(SUM(
				w.opening_balance +
				COALESCE(inc.amount, 0) -
				COALESCE(exp.amount, 0) +
				COALESCE(tr_in.amount, 0) -
				COALESCE(tr_out.amount, 0)
			), 0)::BIGINT
			FROM wallets w
			LEFT JOIN (
				SELECT wallet_id, SUM(amount) AS amount FROM transactions 
				WHERE type = 'INCOME' AND deleted_at IS NULL GROUP BY wallet_id
			) inc ON inc.wallet_id = w.id
			LEFT JOIN (
				SELECT wallet_id, SUM(amount) AS amount FROM transactions 
				WHERE type = 'EXPENSE' AND deleted_at IS NULL GROUP BY wallet_id
			) exp ON exp.wallet_id = w.id
			LEFT JOIN (
				SELECT to_wallet_id, SUM(amount) AS amount FROM transactions 
				WHERE type = 'TRANSFER' AND deleted_at IS NULL GROUP BY to_wallet_id
			) tr_in ON tr_in.to_wallet_id = w.id
			LEFT JOIN (
				SELECT wallet_id, SUM(amount) AS amount FROM transactions 
				WHERE type = 'TRANSFER' AND deleted_at IS NULL GROUP BY wallet_id
			) tr_out ON tr_out.wallet_id = w.id
			WHERE w.household_id = $1 AND w.deleted_at IS NULL`,
			householdID,
		).Scan(&totalBalance)

		if err != nil {
			totalBalance = 0
		}

		// 2. Month income & expense
		now := time.Now()
		startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)

		var totalIncome, totalExpense int64
		_ = q.Pool().QueryRow(
			ctx,
			`SELECT 
				COALESCE(SUM(CASE WHEN type = 'INCOME' THEN amount ELSE 0 END), 0)::BIGINT,
				COALESCE(SUM(CASE WHEN type = 'EXPENSE' THEN amount ELSE 0 END), 0)::BIGINT
			FROM transactions
			WHERE household_id = $1 AND deleted_at IS NULL AND occurred_on >= $2`,
			householdID, startOfMonth,
		).Scan(&totalIncome, &totalExpense)

		// 3. Recent 5 transactions
		rows, err := q.Pool().Query(
			ctx,
			`SELECT t.id, t.type, t.amount, COALESCE(c.name, ''), COALESCE(w.name, ''), t.occurred_on, COALESCE(t.note, '')
			FROM transactions t
			LEFT JOIN categories c ON c.id = t.category_id
			LEFT JOIN wallets w ON w.id = t.wallet_id
			WHERE t.household_id = $1 AND t.deleted_at IS NULL
			ORDER BY t.occurred_on DESC, t.created_at DESC
			LIMIT 5`,
			householdID,
		)

		var recentTransactions []fiber.Map
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var id, txType, categoryName, walletName, note string
				var amount int64
				var occurredOn time.Time
				if err := rows.Scan(&id, &txType, &amount, &categoryName, &walletName, &occurredOn, &note); err == nil {
					recentTransactions = append(recentTransactions, fiber.Map{
						"id":           id,
						"type":         txType,
						"amount":       amount,
						"categoryName": categoryName,
						"walletName":   walletName,
						"occurredOn":   occurredOn.Format("2006-01-02"),
						"note":         note,
					})
				}
			}
		}

		return c.JSON(fiber.Map{
			"totalBalance":       totalBalance,
			"monthIncome":        totalIncome,
			"monthExpense":       totalExpense,
			"netCashflow":        totalIncome - totalExpense,
			"recentTransactions": recentTransactions,
		})
	})
}
