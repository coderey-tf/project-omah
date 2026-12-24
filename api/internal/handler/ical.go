package handler

import (
	"context"
	"fmt"
	"strings"
	"time"

	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
)

// RegisterICalRoutes registers the iCal calendar subscription endpoint.
func RegisterICalRoutes(r fiber.Router, q *database.Queries) {
	r.Get("/ical/:token", func(c *fiber.Ctx) error {
		token := c.Params("token")
		if token == "" {
			return c.Status(fiber.StatusBadRequest).SendString("Token is required")
		}

		ctx := context.Background()
		var householdID string
		var householdName string
		err := q.Pool().QueryRow(
			ctx,
			"SELECT id, name FROM households WHERE ical_token = $1 LIMIT 1",
			token,
		).Scan(&householdID, &householdName)

		if err != nil {
			return c.Status(fiber.StatusNotFound).SendString("Calendar not found")
		}

		now := time.Now().UTC()
		dtstamp := now.Format("20060102T150405Z")

		var b strings.Builder
		b.WriteString("BEGIN:VCALENDAR\r\n")
		b.WriteString("VERSION:2.0\r\n")
		b.WriteString("PRODID:-//OmahKu//Family Calendar//ID\r\n")
		b.WriteString("CALSCALE:GREGORIAN\r\n")
		b.WriteString("METHOD:PUBLISH\r\n")
		b.WriteString(fmt.Sprintf("X-WR-CALNAME:OmahKu - %s\r\n", escapeIcal(householdName)))
		b.WriteString("X-WR-TIMEZONE:Asia/Jakarta\r\n")

		// 1. Fetch recurring bills
		rows, err := q.Pool().Query(
			ctx,
			`SELECT id, name, amount, due_day FROM recurring_bills 
			 WHERE household_id = $1 AND deleted_at IS NULL`,
			householdID,
		)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var id, name string
				var amount int64
				var dueDay int
				if err := rows.Scan(&id, &name, &amount, &dueDay); err == nil {
					// Approximate event for current month
					eventDate := time.Date(now.Year(), now.Month(), dueDay, 0, 0, 0, 0, time.UTC)
					dtStart := eventDate.Format("20060102")
					b.WriteString("BEGIN:VEVENT\r\n")
					b.WriteString(fmt.Sprintf("UID:bill-%s-%s@omahku\r\n", id, dtStart))
					b.WriteString(fmt.Sprintf("DTSTAMP:%s\r\n", dtstamp))
					b.WriteString(fmt.Sprintf("DTSTART;VALUE=DATE:%s\r\n", dtStart))
					b.WriteString(fmt.Sprintf("SUMMARY:Tagihan: %s (Rp %d)\r\n", escapeIcal(name), amount))
					b.WriteString(fmt.Sprintf("DESCRIPTION:Tagihan berkala %s jatuh tempo hari ini\r\n", escapeIcal(name)))
					b.WriteString("STATUS:CONFIRMED\r\n")
					b.WriteString("END:VEVENT\r\n")
				}
			}
		}

		// 2. Fetch reminders
		remRows, err := q.Pool().Query(
			ctx,
			`SELECT id, title, event_date FROM reminders 
			 WHERE household_id = $1`,
			householdID,
		)
		if err == nil {
			defer remRows.Close()
			for remRows.Next() {
				var id, title string
				var eventDate time.Time
				if err := remRows.Scan(&id, &title, &eventDate); err == nil {
					dtStart := eventDate.Format("20060102")
					b.WriteString("BEGIN:VEVENT\r\n")
					b.WriteString(fmt.Sprintf("UID:reminder-%s@omahku\r\n", id))
					b.WriteString(fmt.Sprintf("DTSTAMP:%s\r\n", dtstamp))
					b.WriteString(fmt.Sprintf("DTSTART;VALUE=DATE:%s\r\n", dtStart))
					b.WriteString(fmt.Sprintf("SUMMARY:Pengingat: %s\r\n", escapeIcal(title)))
					b.WriteString("STATUS:CONFIRMED\r\n")
					b.WriteString("END:VEVENT\r\n")
				}
			}
		}

		b.WriteString("END:VCALENDAR\r\n")

		c.Set("Content-Type", "text/calendar; charset=utf-8")
		c.Set("Content-Disposition", `inline; filename="omahku-calendar.ics"`)
		return c.SendString(b.String())
	})
}

func escapeIcal(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, ",", "\\,")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}
