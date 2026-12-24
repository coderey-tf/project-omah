package handler

import (
	"context"
	"strings"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

type CreateDocumentRequest struct {
	Title       string  `json:"title"`
	Category    string  `json:"category"` // IDENTITY, PROPERTY, VEHICLE, INSURANCE, WARRANTY, OTHER
	FilePath    string  `json:"filePath"`
	FileSize    int     `json:"fileSize"`
	MimeType    string  `json:"mimeType"`
	Description *string `json:"description"`
	ExpiryDate  *string `json:"expiryDate"` // YYYY-MM-DD
	ReminderID  *string `json:"reminderId"`
}

// RegisterVaultRoutes registers endpoints for document vault management.
func RegisterVaultRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/vault")

	// GET /vault
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		category := c.Query("category")
		ctx := context.Background()

		query := `
			SELECT 
				v.id, v.title, v.category, v.file_path, v.file_size, v.mime_type,
				v.description, v.expiry_date, v.reminder_id, v.created_by_id,
				COALESCE(p.display_name, ''), v.created_at
			FROM document_vaults v
			LEFT JOIN profiles p ON p.id = v.created_by_id
			WHERE v.household_id = $1 AND v.deleted_at IS NULL
		`
		args := []any{householdID}
		argIdx := 2

		if category != "" && category != "ALL" {
			query += fmtArg(" AND v.category = $%d", argIdx)
			args = append(args, category)
			argIdx++
		}

		query += " ORDER BY v.created_at DESC"

		rows, err := q.Pool().Query(ctx, query, args...)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var documents []fiber.Map
		for rows.Next() {
			var id, title, cat, filePath, mimeType, createdByID, uploaderName string
			var description, reminderID *string
			var fileSize int
			var expiryDate *time.Time
			var createdAt time.Time

			if err := rows.Scan(
				&id, &title, &cat, &filePath, &fileSize, &mimeType,
				&description, &expiryDate, &reminderID, &createdByID,
				&uploaderName, &createdAt,
			); err == nil {
				var expStr *string
				if expiryDate != nil {
					s := expiryDate.Format("2006-01-02")
					expStr = &s
				}
				documents = append(documents, fiber.Map{
					"id":           id,
					"title":        title,
					"category":     cat,
					"filePath":     filePath,
					"fileSize":     fileSize,
					"mimeType":     mimeType,
					"description":  description,
					"expiryDate":   expStr,
					"reminderId":   reminderID,
					"createdById":  createdByID,
					"uploaderName": uploaderName,
					"createdAt":    createdAt,
				})
			}
		}

		return c.JSON(fiber.Map{"documents": documents})
	})

	// POST /vault
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		userID := GetUserID(c)

		var req CreateDocumentRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		req.Title = strings.TrimSpace(req.Title)
		if req.Title == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Judul dokumen wajib diisi"})
		}
		if req.Category == "" {
			req.Category = "OTHER"
		}

		var expiryDate *time.Time
		if req.ExpiryDate != nil && *req.ExpiryDate != "" {
			if d, err := time.Parse("2006-01-02", *req.ExpiryDate); err == nil {
				expiryDate = &d
			}
		}

		ctx := context.Background()
		var newID string
		err := q.Pool().QueryRow(
			ctx,
			`INSERT INTO document_vaults (
				household_id, title, category, file_path, file_size, mime_type, description,
				expiry_date, reminder_id, created_by_id, created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id`,
			householdID, req.Title, req.Category, req.FilePath, req.FileSize, req.MimeType,
			req.Description, expiryDate, req.ReminderID, userID,
		).Scan(&newID)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "id": newID})
	})

	// DELETE /vault/:id
	group.Delete("/:id", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		docID := c.Params("id")

		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			"UPDATE document_vaults SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND household_id = $2",
			docID, householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})
}
