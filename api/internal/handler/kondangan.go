package handler

import (
	"context"
	"strings"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

type CreateKondanganRequest struct {
	Type              string  `json:"type"` // RECEIVED, GIVEN
	PersonName        string  `json:"personName"`
	EventName         string  `json:"eventName"`
	EventDate         string  `json:"eventDate"` // YYYY-MM-DD
	Amount            *int64  `json:"amount"`
	GiftItem          *string `json:"giftItem"`
	Notes             *string `json:"notes"`
	CreateTransaction bool    `json:"createTransaction"`
	WalletID          *string `json:"walletId"`
}

type KondanganImportRow struct {
	Type       string `json:"type"`
	PersonName string `json:"personName"`
	EventName  string `json:"eventName"`
	EventDate  string `json:"eventDate"`
	Amount     int64  `json:"amount"`
	GiftItem   string `json:"giftItem"`
	Notes      string `json:"notes"`
	Valid      bool   `json:"valid"`
	Error      string `json:"error,omitempty"`
}

// RegisterKondanganRoutes registers endpoints for Kondangan management & import/export.
func RegisterKondanganRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/kondangan")

	// GET /kondangan
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		kType := c.Query("type")
		search := c.Query("search")
		ctx := context.Background()

		query := `
			SELECT id, type, person_name, event_name, event_date, amount, gift_item, notes, transaction_id, created_at
			FROM kondangan_records
			WHERE household_id = $1 AND deleted_at IS NULL
		`
		args := []any{householdID}
		argIdx := 2

		if kType != "" && kType != "ALL" {
			query += fmtArg(" AND type = $%d", argIdx)
			args = append(args, kType)
			argIdx++
		}
		if search != "" {
			query += fmtArg(" AND (person_name ILIKE $%d OR event_name ILIKE $%d)", argIdx, argIdx)
			args = append(args, "%"+search+"%")
			argIdx++
		}

		query += " ORDER BY event_date DESC, created_at DESC"

		rows, err := q.Pool().Query(ctx, query, args...)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var records []fiber.Map
		for rows.Next() {
			var id, recType, personName, eventName string
			var giftItem, notes *string
			var transactionID *string
			var amount *int64
			var eventDate, createdAt time.Time

			if err := rows.Scan(&id, &recType, &personName, &eventName, &eventDate, &amount, &giftItem, &notes, &transactionID, &createdAt); err == nil {
				records = append(records, fiber.Map{
					"id":            id,
					"type":          recType,
					"personName":    personName,
					"eventName":     eventName,
					"eventDate":     eventDate.Format("2006-01-02"),
					"amount":        amount,
					"giftItem":      giftItem,
					"notes":         notes,
					"transactionId": transactionID,
					"createdAt":     createdAt,
				})
			}
		}

		// Calculate summary totals
		var totalReceived, totalGiven int64
		_ = q.Pool().QueryRow(
			ctx,
			`SELECT 
				COALESCE(SUM(CASE WHEN type = 'RECEIVED' THEN amount ELSE 0 END), 0)::BIGINT,
				COALESCE(SUM(CASE WHEN type = 'GIVEN' THEN amount ELSE 0 END), 0)::BIGINT
			FROM kondangan_records
			WHERE household_id = $1 AND deleted_at IS NULL`,
			householdID,
		).Scan(&totalReceived, &totalGiven)

		return c.JSON(fiber.Map{
			"records":       records,
			"totalReceived": totalReceived,
			"totalGiven":    totalGiven,
		})
	})

	// POST /kondangan
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		userID := GetUserID(c)

		var req CreateKondanganRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}

		req.PersonName = strings.TrimSpace(req.PersonName)
		if req.PersonName == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Nama orang / kerabat wajib diisi"})
		}
		req.EventName = strings.TrimSpace(req.EventName)
		if req.EventName == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Nama acara wajib diisi"})
		}
		if req.Type == "" {
			req.Type = "GIVEN"
		}

		eventDate, err := time.Parse("2006-01-02", req.EventDate)
		if err != nil {
			eventDate = time.Now()
		}

		ctx := context.Background()

		// Optional automatic transaction creation
		var transactionID *string
		if req.Type == "GIVEN" && req.Amount != nil && *req.Amount > 0 && req.CreateTransaction && req.WalletID != nil {
			var categoryID string
			err := q.Pool().QueryRow(
				ctx,
				"SELECT id FROM categories WHERE household_id = $1 AND name = 'Kondangan & Hadiah' AND kind = 'EXPENSE' LIMIT 1",
				householdID,
			).Scan(&categoryID)

			if err != nil {
				_ = q.Pool().QueryRow(
					ctx,
					"INSERT INTO categories (household_id, name, kind, icon, is_archived, created_at, updated_at) VALUES ($1, 'Kondangan & Hadiah', 'EXPENSE', 'Gift', false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) RETURNING id",
					householdID,
				).Scan(&categoryID)
			}

			var txID string
			err = q.Pool().QueryRow(
				ctx,
				`INSERT INTO transactions (household_id, type, amount, category_id, wallet_id, occurred_on, note, created_by_id, created_at, updated_at)
				 VALUES ($1, 'EXPENSE', $2, $3, $4, $5, $6, $7, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
				 RETURNING id`,
				householdID, *req.Amount, categoryID, *req.WalletID, eventDate, "Kondangan: "+req.EventName+" ("+req.PersonName+")", userID,
			).Scan(&txID)

			if err == nil {
				transactionID = &txID
			}
		}

		var newID string
		err = q.Pool().QueryRow(
			ctx,
			`INSERT INTO kondangan_records (
				household_id, type, person_name, event_name, event_date, amount, gift_item, notes, transaction_id,
				created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id`,
			householdID, req.Type, req.PersonName, req.EventName, eventDate, req.Amount, req.GiftItem, req.Notes, transactionID,
		).Scan(&newID)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "id": newID})
	})

	// POST /kondangan/preview
	group.Post("/preview", func(c *fiber.Ctx) error {
		var body struct {
			Rows []KondanganImportRow `json:"rows"`
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid rows format"})
		}

		var previewed []KondanganImportRow
		validCount := 0
		invalidCount := 0

		for _, row := range body.Rows {
			r := row
			r.Valid = true
			if strings.TrimSpace(r.PersonName) == "" {
				r.Valid = false
				r.Error = "Nama kerabat kosong"
			} else if strings.TrimSpace(r.EventName) == "" {
				r.Valid = false
				r.Error = "Nama acara kosong"
			} else if _, err := time.Parse("2006-01-02", r.EventDate); err != nil {
				r.Valid = false
				r.Error = "Format tanggal tidak valid (YYYY-MM-DD)"
			}

			if r.Valid {
				validCount++
			} else {
				invalidCount++
			}
			previewed = append(previewed, r)
		}

		return c.JSON(fiber.Map{
			"total":        len(previewed),
			"validCount":   validCount,
			"invalidCount": invalidCount,
			"preview":      previewed,
		})
	})

	// POST /kondangan/import
	group.Post("/import", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)

		var body struct {
			Rows []KondanganImportRow `json:"rows"`
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid rows payload"})
		}

		ctx := context.Background()
		imported := 0

		for _, row := range body.Rows {
			if strings.TrimSpace(row.PersonName) == "" || strings.TrimSpace(row.EventName) == "" {
				continue
			}
			eventDate, err := time.Parse("2006-01-02", row.EventDate)
			if err != nil {
				eventDate = time.Now()
			}
			kType := "GIVEN"
			if strings.ToUpper(row.Type) == "RECEIVED" {
				kType = "RECEIVED"
			}

			var giftItemPtr, notesPtr *string
			if row.GiftItem != "" {
				giftItemPtr = &row.GiftItem
			}
			if row.Notes != "" {
				notesPtr = &row.Notes
			}

			_, err = q.Pool().Exec(
				ctx,
				`INSERT INTO kondangan_records (
					household_id, type, person_name, event_name, event_date, amount, gift_item, notes, created_at, updated_at
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
				householdID, kType, row.PersonName, row.EventName, eventDate, row.Amount, giftItemPtr, notesPtr,
			)
			if err == nil {
				imported++
			}
		}

		return c.JSON(fiber.Map{
			"success":  true,
			"imported": imported,
		})
	})

	// DELETE /kondangan/:id
	group.Delete("/:id", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		recordID := c.Params("id")

		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			"UPDATE kondangan_records SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND household_id = $2",
			recordID, householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})
}
