package handler

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"omahku-api/internal/config"
	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

// RegisterReceiptRoutes registers the AI receipt scanning route.
func RegisterReceiptRoutes(r fiber.Router, q *database.Queries, cfg *config.Config) {
	group := r.Group("/receipt")

	group.Post("/scan", func(c *fiber.Ctx) error {
		if cfg.GeminiAPIKey == "" {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"success": false,
				"error":   "GEMINI_API_KEY is not configured on the server",
			})
		}

		fileHeader, err := c.FormFile("file")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Tidak ada file bukti pembayaran yang diunggah",
			})
		}

		file, err := fileHeader.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"error":   "Gagal membaca file gambar",
			})
		}
		defer file.Close()

		buf := make([]byte, fileHeader.Size)
		if _, err := file.Read(buf); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"error":   "Gagal memproses byte file",
			})
		}

		base64Data := base64.StdEncoding.EncodeToString(buf)
		mimeType := fileHeader.Header.Get("Content-Type")
		if mimeType == "" {
			mimeType = "image/jpeg"
		}

		// Prompt Gemini for structured receipt extraction
		prompt := `Kamu adalah asisten pengenal struk pembayaran dan invoice berbahasa Indonesia.
Analisis gambar struk/bukti transfer ini dan ekstrak dalam JSON murni:
{
  "merchant": "Nama toko / merchant",
  "date": "YYYY-MM-DD",
  "total": 123456,
  "confidence": 0.95,
  "notes": "Ringkasan ringkas belanjaan"
}
Jika total tidak ditemukan, beri angka 0. Balas HANYA JSON tanpa markdown atau penjelasan.`

		reqBody := map[string]any{
			"contents": []map[string]any{
				{
					"parts": []map[string]any{
						{"text": prompt},
						{
							"inlineData": map[string]string{
								"mimeType": mimeType,
								"data":     base64Data,
							},
						},
					},
				},
			},
		}

		jsonBytes, _ := json.Marshal(reqBody)
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash:generateContent?key=%s", cfg.GeminiAPIKey)

		client := &http.Client{Timeout: 30 * time.Second}
		resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonBytes))
		if err != nil {
			log.Error().Err(err).Msg("Gemini API call failed")
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
				"success": false,
				"error":   "Gagal menghubungi layanan AI Gemini",
			})
		}
		defer resp.Body.Close()

		var geminiResp struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil || len(geminiResp.Candidates) == 0 {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
				"success": false,
				"error":   "Gagal memparsing respon dari model AI",
			})
		}

		rawText := geminiResp.Candidates[0].Content.Parts[0].Text

		return c.JSON(fiber.Map{
			"success": true,
			"raw":     rawText,
		})
	})
}
