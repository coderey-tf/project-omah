package handler

import (
	"context"
	"strings"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

type CreateAssetRequest struct {
	Name           string  `json:"name"`
	Type           string  `json:"type"` // VEHICLE_CAR, VEHICLE_MOTORCYCLE, ELECTRONIC, HOME_APPLIANCE, JEWELRY_VALUABLE, OTHER
	BrandModel     *string `json:"brandModel"`
	PurchaseDate   *string `json:"purchaseDate"`
	PurchasePrice  *int64  `json:"purchasePrice"`
	SerialNumber   *string `json:"serialNumber"`
	WarrantyExpiry *string `json:"warrantyExpiry"`
	LicensePlate   *string `json:"licensePlate"`
	CurrentMileage *int    `json:"currentMileage"`
	Note           *string `json:"note"`
}

type CreateServiceLogRequest struct {
	ServiceDate   string  `json:"serviceDate"` // YYYY-MM-DD
	Mileage       *int    `json:"mileage"`
	ServiceCenter *string `json:"serviceCenter"`
	Description   string  `json:"description"`
	Cost          int64   `json:"cost"`
	NextDueDate   *string `json:"nextDueDate"`
	NextMileage   *int    `json:"nextMileage"`
}

// RegisterAssetRoutes registers endpoints for managing family assets and vehicle maintenance.
func RegisterAssetRoutes(r fiber.Router, q *database.Queries) {
	group := r.Group("/assets")

	// GET /assets
	group.Get("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		ctx := context.Background()

		rows, err := q.Pool().Query(
			ctx,
			`SELECT 
				id, name, type, brand_model, purchase_date, purchase_price,
				serial_number, warranty_expiry, license_plate, current_mileage, note
			FROM assets
			WHERE household_id = $1 AND deleted_at IS NULL
			ORDER BY type ASC, name ASC`,
			householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var assets []fiber.Map
		for rows.Next() {
			var id, name, assetType string
			var brandModel, serialNumber, licensePlate, note *string
			var purchaseDate, warrantyExpiry *time.Time
			var purchasePrice *int64
			var currentMileage *int

			if err := rows.Scan(
				&id, &name, &assetType, &brandModel, &purchaseDate, &purchasePrice,
				&serialNumber, &warrantyExpiry, &licensePlate, &currentMileage, &note,
			); err == nil {
				var pDateStr, wExpStr *string
				if purchaseDate != nil {
					s := purchaseDate.Format("2006-01-02")
					pDateStr = &s
				}
				if warrantyExpiry != nil {
					s := warrantyExpiry.Format("2006-01-02")
					wExpStr = &s
				}

				assets = append(assets, fiber.Map{
					"id":             id,
					"name":           name,
					"type":           assetType,
					"brandModel":     brandModel,
					"purchaseDate":   pDateStr,
					"purchasePrice":  purchasePrice,
					"serialNumber":   serialNumber,
					"warrantyExpiry": wExpStr,
					"licensePlate":   licensePlate,
					"currentMileage": currentMileage,
					"note":           note,
				})
			}
		}

		return c.JSON(fiber.Map{"assets": assets})
	})

	// POST /assets
	group.Post("/", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)

		var req CreateAssetRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Nama aset wajib diisi"})
		}
		if req.Type == "" {
			req.Type = "OTHER"
		}

		var purchaseDate, warrantyExpiry *time.Time
		if req.PurchaseDate != nil && *req.PurchaseDate != "" {
			if d, err := time.Parse("2006-01-02", *req.PurchaseDate); err == nil {
				purchaseDate = &d
			}
		}
		if req.WarrantyExpiry != nil && *req.WarrantyExpiry != "" {
			if d, err := time.Parse("2006-01-02", *req.WarrantyExpiry); err == nil {
				warrantyExpiry = &d
			}
		}

		ctx := context.Background()
		var newID string
		err := q.Pool().QueryRow(
			ctx,
			`INSERT INTO assets (
				household_id, name, type, brand_model, purchase_date, purchase_price,
				serial_number, warranty_expiry, license_plate, current_mileage, note,
				created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id`,
			householdID, req.Name, req.Type, req.BrandModel, purchaseDate, req.PurchasePrice,
			req.SerialNumber, warrantyExpiry, req.LicensePlate, req.CurrentMileage, req.Note,
		).Scan(&newID)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "id": newID})
	})

	// GET /assets/:id/services
	group.Get("/:id/services", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		assetID := c.Params("id")
		ctx := context.Background()

		rows, err := q.Pool().Query(
			ctx,
			`SELECT id, service_date, mileage, service_center, description, cost, next_due_date, next_mileage
			 FROM asset_service_logs
			 WHERE asset_id = $1 AND household_id = $2
			 ORDER BY service_date DESC`,
			assetID, householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var logs []fiber.Map
		for rows.Next() {
			var id, description string
			var serviceCenter *string
			var serviceDate time.Time
			var cost int64
			var mileage, nextMileage *int
			var nextDueDate *time.Time

			if err := rows.Scan(&id, &serviceDate, &mileage, &serviceCenter, &description, &cost, &nextDueDate, &nextMileage); err == nil {
				var nextDueStr *string
				if nextDueDate != nil {
					s := nextDueDate.Format("2006-01-02")
					nextDueStr = &s
				}
				logs = append(logs, fiber.Map{
					"id":            id,
					"serviceDate":   serviceDate.Format("2006-01-02"),
					"mileage":       mileage,
					"serviceCenter": serviceCenter,
					"description":   description,
					"cost":          cost,
					"nextDueDate":   nextDueStr,
					"nextMileage":   nextMileage,
				})
			}
		}

		return c.JSON(fiber.Map{"serviceLogs": logs})
	})

	// POST /assets/:id/services
	group.Post("/:id/services", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		assetID := c.Params("id")

		var req CreateServiceLogRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
		}
		serviceDate, err := time.Parse("2006-01-02", req.ServiceDate)
		if err != nil {
			serviceDate = time.Now()
		}

		var nextDueDate *time.Time
		if req.NextDueDate != nil && *req.NextDueDate != "" {
			if d, err := time.Parse("2006-01-02", *req.NextDueDate); err == nil {
				nextDueDate = &d
			}
		}

		ctx := context.Background()
		var newID string
		err = q.Pool().QueryRow(
			ctx,
			`INSERT INTO asset_service_logs (
				asset_id, household_id, service_date, mileage, service_center, description,
				cost, next_due_date, next_mileage, created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id`,
			assetID, householdID, serviceDate, req.Mileage, req.ServiceCenter, req.Description,
			req.Cost, nextDueDate, req.NextMileage,
		).Scan(&newID)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		// Also update current_mileage on asset if service mileage is higher
		if req.Mileage != nil {
			_, _ = q.Pool().Exec(
				ctx,
				"UPDATE assets SET current_mileage = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2 AND (current_mileage IS NULL OR current_mileage < $1)",
				*req.Mileage, assetID,
			)
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "id": newID})
	})

	// DELETE /assets/:id
	group.Delete("/:id", func(c *fiber.Ctx) error {
		householdID := GetHouseholdID(c)
		assetID := c.Params("id")

		ctx := context.Background()
		_, err := q.Pool().Exec(
			ctx,
			"UPDATE assets SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND household_id = $2",
			assetID, householdID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"success": true})
	})
}
