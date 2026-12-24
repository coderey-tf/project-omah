package handler

import (
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

// RegisterExportRoutes registers data export endpoints (CSV).
func RegisterExportRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/export")

	// GET /export/csv (transactions)
	group.Get("/csv", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		ctx := context.Background()

		rows, err := q.Pool().Query(
			ctx,
			`SELECT 
				t.occurred_on, t.type, COALESCE(c.name, '-'), COALESCE(w.name, '-'),
				t.amount, COALESCE(t.note, '')
			FROM transactions t
			LEFT JOIN categories c ON c.id = t.category_id
			LEFT JOIN wallets w ON w.id = t.wallet_id
			WHERE t.household_id = $1 AND t.deleted_at IS NULL
			ORDER BY t.occurred_on DESC`,
			householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var b strings.Builder
		w := csv.NewWriter(&b)
		_ = w.Write([]string{"Tanggal", "Tipe", "Kategori", "Dompet", "Nominal", "Catatan"})

		for rows.Next() {
			var txType, category, wallet, note string
			var amount int64
			var occurredOn time.Time
			if err := rows.Scan(&occurredOn, &txType, &category, &wallet, &amount, &note); err == nil {
				_ = w.Write([]string{
					occurredOn.Format("2006-01-02"),
					txType,
					category,
					wallet,
					fmt.Sprintf("%d", amount),
					note,
				})
			}
		}
		w.Flush()

		filename := fmt.Sprintf("transaksi-omahku-%s.csv", time.Now().Format("20060102"))
		c.Set("Content-Type", "text/csv; charset=utf-8")
		c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		return c.SendString(b.String())
	})

	// GET /export/kondangan
	group.Get("/kondangan", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		ctx := context.Background()

		rows, err := q.Pool().Query(
			ctx,
			`SELECT 
				event_date, type, person_name, event_name, COALESCE(amount, 0),
				COALESCE(gift_item, ''), COALESCE(notes, '')
			FROM kondangan_records
			WHERE household_id = $1 AND deleted_at IS NULL
			ORDER BY event_date DESC`,
			householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var b strings.Builder
		w := csv.NewWriter(&b)
		_ = w.Write([]string{"Tanggal", "Tipe", "Nama Kerabat", "Nama Acara", "Nominal", "Barang Hadiah", "Catatan"})

		for rows.Next() {
			var kType, personName, eventName, giftItem, notes string
			var amount int64
			var eventDate time.Time
			if err := rows.Scan(&eventDate, &kType, &personName, &eventName, &amount, &giftItem, &notes); err == nil {
				_ = w.Write([]string{
					eventDate.Format("2006-01-02"),
					kType,
					personName,
					eventName,
					fmt.Sprintf("%d", amount),
					giftItem,
					notes,
				})
			}
		}
		w.Flush()

		filename := fmt.Sprintf("kondangan-omahku-%s.csv", time.Now().Format("20060102"))
		c.Set("Content-Type", "text/csv; charset=utf-8")
		c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		return c.SendString(b.String())
	})
}
