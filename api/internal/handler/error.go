package handler

import (
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

// ErrorHandler formats all errors consistently for HTTP responses.
func ErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	var e *fiber.Error
	if errors.As(err, &e) {
		code = e.Code
	}

	log.Error().Err(err).Int("status", code).Str("path", c.Path()).Msg("Request failed")

	return c.Status(code).JSON(fiber.Map{
		"error":  err.Error(),
		"status": code,
	})
}

// GetHouseholdID retrieves the authenticated household ID from context locals.
func GetHouseholdID(c *fiber.Ctx) string {
	if val, ok := c.Locals("householdId").(string); ok {
		return val
	}
	return ""
}

// GetUserID retrieves the authenticated user ID from context locals.
func GetUserID(c *fiber.Ctx) string {
	if val, ok := c.Locals("userId").(string); ok {
		return val
	}
	return ""
}

// GetUserEmail retrieves the authenticated user's email from context locals.
func GetUserEmail(c *fiber.Ctx) string {
	if val, ok := c.Locals("userEmail").(string); ok {
		return val
	}
	return ""
}

// GetUserRole retrieves the user role from context locals.
func GetUserRole(c *fiber.Ctx) string {
	if val, ok := c.Locals("role").(string); ok {
		return val
	}
	return "MEMBER"
}

// fmtArg formats parameterized SQL arguments dynamically.
func fmtArg(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

