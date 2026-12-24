package middleware

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	"omahku-api/internal/config"
	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"github.com/rs/zerolog/log"
)

const (
	DefaultTestHouseholdID = "a0000000-0000-4000-8000-000000000001"
	DefaultTestAdminID     = "a0000000-0000-4000-8000-000000000002"
)

type SessionCookie struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	HouseholdID string `json:"householdId"`
	IsTesting   bool   `json:"isTesting"`
}

// Auth validates authentication via Supabase JWT or omah_session cookie.
func Auth(cfg *config.Config, queries *database.Queries) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var (
			userID      string
			email       string
			householdID string
			role        string = "MEMBER"
		)

		// 1. Check Authorization Bearer header
		authHeader := c.Get("Authorization")
		if authHeader != "" && strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			tokenStr := strings.TrimSpace(authHeader[7:])
			if tokenStr != "" {
				parsedToken, err := parseSupabaseToken(tokenStr, cfg)
				if err == nil && parsedToken != nil {
					userID = parsedToken.Subject()
					if emailClaim, ok := parsedToken.Get("email"); ok {
						email, _ = emailClaim.(string)
					}
					if roleClaim, ok := parsedToken.Get("role"); ok {
						role, _ = roleClaim.(string)
					}
				} else {
					log.Warn().Err(err).Msg("Failed to parse Bearer token")
				}
			}
		}

		// 2. Check omah_session cookie if no valid Bearer token
		if userID == "" {
			sessionCookie := c.Cookies("omah_session")
			if sessionCookie != "" {
				unescaped, err := url.QueryUnescape(sessionCookie)
				if err != nil {
					unescaped = sessionCookie
				}

				var sess SessionCookie
				if err := json.Unmarshal([]byte(unescaped), &sess); err == nil && sess.ID != "" {
					userID = sess.ID
					email = sess.Email
					householdID = sess.HouseholdID
					if sess.Role != "" {
						role = sess.Role
					}

					if householdID == "" && (sess.IsTesting || strings.Contains(sess.Email, "test") || sess.ID == DefaultTestAdminID) {
						householdID = DefaultTestHouseholdID
					}
				}
			}
		}

		// 3. Fallback for testing mode or browser direct inspection (?dev=1) in development
		if userID == "" && !cfg.IsProduction() && (cfg.IsTestingMode() || c.Query("dev") == "1" || c.Get("X-Dev-Mode") == "1") {
			userID = DefaultTestAdminID
			email = "admin@omahku.local"
			householdID = DefaultTestHouseholdID
			role = "ADMIN"
			log.Debug().Msg("Auth: using dev testing account (?dev=1 or testing mode)")
		}

		// If still unauthenticated, return 401
		if userID == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Unauthorized",
				"message": "Valid authentication token or session cookie is required (atau gunakan ?dev=1 untuk pengujian lokal)",
			})
		}

		// 4. Resolve householdId and ensure valid profile
		if queries != nil && queries.Pool() != nil {
			if householdID == "" || householdID == DefaultTestHouseholdID {
				var dbHouseholdID string
				err := queries.Pool().QueryRow(
					context.Background(),
					"SELECT household_id FROM profiles WHERE id = $1 LIMIT 1",
					userID,
				).Scan(&dbHouseholdID)

				if err == nil && dbHouseholdID != "" {
					householdID = dbHouseholdID
				} else {
					// Fallback to first existing household in database
					var firstHouseholdID string
					if err := queries.Pool().QueryRow(
						context.Background(),
						"SELECT id FROM households ORDER BY created_at ASC LIMIT 1",
					).Scan(&firstHouseholdID); err == nil && firstHouseholdID != "" {
						householdID = firstHouseholdID
					}
				}
			}

			if householdID == "" {
				householdID = DefaultTestHouseholdID
			}

			// Ensure userID corresponds to a valid profile belonging to this household
			var verifiedProfileID string
			err := queries.Pool().QueryRow(
				context.Background(),
				"SELECT id FROM profiles WHERE id = $1 AND household_id = $2 LIMIT 1",
				userID, householdID,
			).Scan(&verifiedProfileID)

			if err != nil || verifiedProfileID == "" {
				// User does not exist in profiles or belongs to another household.
				// Find the first profile in this household so foreign keys succeed.
				var fallbackProfileID string
				if err := queries.Pool().QueryRow(
					context.Background(),
					"SELECT id FROM profiles WHERE household_id = $1 ORDER BY created_at ASC LIMIT 1",
					householdID,
				).Scan(&fallbackProfileID); err == nil && fallbackProfileID != "" {
					log.Debug().Str("incomingUserID", userID).Str("resolvedProfileID", fallbackProfileID).Msg("Auth: mapped user to valid profile in household")
					userID = fallbackProfileID
				}
			}
		}

		if householdID == "" {
			householdID = DefaultTestHouseholdID
		}

		// Attach context locals
		c.Locals("userId", userID)
		c.Locals("userEmail", email)
		c.Locals("householdId", householdID)
		c.Locals("role", role)

		return c.Next()
	}
}

func parseSupabaseToken(tokenStr string, cfg *config.Config) (jwt.Token, error) {
	// If a real JWT secret is configured, attempt HMAC-SHA256 signature verification
	if cfg.SupabaseJWTSecret != "" && cfg.SupabaseJWTSecret != "your-supabase-jwt-secret" {
		t, err := jwt.Parse([]byte(tokenStr), jwt.WithKey(jwa.HS256, []byte(cfg.SupabaseJWTSecret)))
		if err == nil {
			return t, nil
		}
		if cfg.IsProduction() {
			return nil, err
		}
		log.Warn().Err(err).Msg("JWT signature verification failed with configured secret; falling back to payload claims in development")
	}

	// In development or when placeholder secret is used, decode JWT claims directly
	return jwt.ParseInsecure([]byte(tokenStr))
}

