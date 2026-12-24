package config

import (
	"os"
	"strings"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	// Server
	Port   string
	AppEnv string

	// Database
	DatabaseURL string

	// Supabase Auth
	SupabaseURL       string
	SupabaseAnonKey   string
	SupabaseJWTSecret string
	SupabaseJWKSURL   string

	// CORS
	CorsOrigins string

	// Cron
	CronSecret string

	// Telegram
	TelegramBotToken     string
	TelegramWebhookSecret string

	// WhatsApp (WAHA)
	WahaBaseURL string
	WahaAPIKey  string

	// Gemini AI
	GeminiAPIKey string
}

// Load reads environment variables and returns a Config struct.
// It loads .env automatically if present and uses sensible defaults for development.
func Load() *Config {
	loadDotEnv()

	return &Config{
		Port:   envOrDefault("PORT", "8080"),
		AppEnv: envOrDefault("APP_ENV", "development"),

		DatabaseURL: mustEnv("DATABASE_URL"),

		SupabaseURL:       envOrDefault("SUPABASE_URL", ""),
		SupabaseAnonKey:   envOrDefault("SUPABASE_ANON_KEY", ""),
		SupabaseJWTSecret: envOrDefault("SUPABASE_JWT_SECRET", ""),
		SupabaseJWKSURL:   envOrDefault("SUPABASE_JWKS_URL", ""),

		CorsOrigins: envOrDefault("CORS_ORIGINS", "http://localhost:3000"),

		CronSecret: envOrDefault("CRON_SECRET", ""),

		TelegramBotToken:     envOrDefault("TELEGRAM_BOT_TOKEN", ""),
		TelegramWebhookSecret: envOrDefault("TELEGRAM_WEBHOOK_SECRET", ""),

		WahaBaseURL: envOrDefault("WAHA_BASE_URL", "http://localhost:3008"),
		WahaAPIKey:  envOrDefault("WAHA_API_KEY", ""),

		GeminiAPIKey: envOrDefault("GEMINI_API_KEY", ""),
	}
}

// IsProduction returns true if the app is running in production mode.
func (c *Config) IsProduction() bool {
	return strings.ToLower(c.AppEnv) == "production"
}

// IsTestingMode returns true when Supabase auth is not configured,
// meaning we fall back to omah_session cookie-based auth.
func (c *Config) IsTestingMode() bool {
	return c.SupabaseAnonKey == "" || c.SupabaseAnonKey == "placeholder-anon-key"
}

func envOrDefault(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		// In development, allow empty for graceful startup
		if envOrDefault("APP_ENV", "development") != "production" {
			return ""
		}
		panic("required environment variable not set: " + key)
	}
	return v
}

// loadDotEnv parses a .env file in the current working directory if it exists.
func loadDotEnv() {
	content, err := os.ReadFile(".env")
	if err != nil {
		return
	}
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			k := strings.TrimSpace(parts[0])
			v := strings.TrimSpace(parts[1])
			v = strings.Trim(v, `"'`)
			// Only set if not already present in environment
			if os.Getenv(k) == "" {
				os.Setenv(k, v)
			}
		}
	}
}

