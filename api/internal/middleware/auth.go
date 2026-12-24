package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"omahku-api/internal/config"
	"omahku-api/internal/database"

	"github.com/gofiber/fiber/v2"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"github.com/rs/zerolog/log"
)

type SessionCookie struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	HouseholdID string `json:"householdId"`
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

		// 2. Check HMAC-signed omah_session cookie if no valid Bearer token
		if userID == "" {
			sessionCookie := c.Cookies("omah_session")
			if sessionCookie != "" {
				if sess, ok := verifySessionCookie(sessionCookie, cfg); ok {
					userID = sess.ID
					email = sess.Email
					householdID = sess.HouseholdID
					if sess.Role != "" {
						role = sess.Role
					}
				} else {
					log.Warn().Msg("Rejected invalid or forged omah_session cookie")
				}
			}
		}

		// If still unauthenticated, return 401
		if userID == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Unauthorized",
				"message": "Valid authentication token or session cookie is required",
			})
		}

		// 4. Verify authenticated user exists in profiles and bind to their authoritative household & role
		if queries != nil && queries.Pool() != nil {
			var dbHouseholdID, dbRole string
			err := queries.Pool().QueryRow(
				context.Background(),
				"SELECT household_id, role::text FROM profiles WHERE id = $1 LIMIT 1",
				userID,
			).Scan(&dbHouseholdID, &dbRole)

			if err != nil || dbHouseholdID == "" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error":   "Unauthorized",
					"message": "Authenticated profile not found",
				})
			}

			householdID = dbHouseholdID
			if dbRole != "" {
				role = dbRole
			}
		}

		// Attach context locals
		c.Locals("userId", userID)
		c.Locals("userEmail", email)
		c.Locals("householdId", householdID)
		c.Locals("role", role)

		return c.Next()
	}
}

func verifySessionCookie(raw string, cfg *config.Config) (SessionCookie, bool) {
	var sess SessionCookie

	secret := cfg.SessionSecret
	if len(secret) < 16 {
		if cfg.IsProduction() {
			return sess, false
		}
		secret = "dev-only-insecure-session-secret-change-me"
	}

	unescaped, err := url.QueryUnescape(raw)
	if err != nil {
		unescaped = raw
	}

	dotIdx := strings.IndexByte(unescaped, '.')
	if dotIdx <= 0 {
		return sess, false
	}

	payload := unescaped[:dotIdx]
	sig := unescaped[dotIdx+1:]
	if payload == "" || sig == "" {
		return sess, false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	expectedSig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(sig), []byte(expectedSig)) {
		return sess, false
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return sess, false
	}

	if err := json.Unmarshal(payloadBytes, &sess); err != nil || sess.ID == "" || sess.HouseholdID == "" {
		return sess, false
	}

	return sess, true
}

func parseSupabaseToken(tokenStr string, cfg *config.Config) (jwt.Token, error) {
	// If a real JWT secret is configured, verify HMAC-SHA256 signature
	if cfg.SupabaseJWTSecret != "" && cfg.SupabaseJWTSecret != "your-supabase-jwt-secret" {
		t, err := jwt.Parse([]byte(tokenStr), jwt.WithKey(jwa.HS256, []byte(cfg.SupabaseJWTSecret)))
		if err == nil {
			return t, nil
		}
		if cfg.IsProduction() {
			return nil, err
		}
		log.Warn().Err(err).Msg("JWT signature verification failed with configured secret; falling back to payload claims in development")
		return jwt.ParseInsecure([]byte(tokenStr))
	}

	// Never accept unsigned/unverified JWT tokens in production
	if cfg.IsProduction() {
		return nil, fmt.Errorf("SUPABASE_JWT_SECRET is not configured")
	}

	return jwt.ParseInsecure([]byte(tokenStr))
}

