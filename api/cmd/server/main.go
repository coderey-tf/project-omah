package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"omahku-api/internal/config"
	"omahku-api/internal/database"
	"omahku-api/internal/handler"
	"omahku-api/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// ── Logger ──────────────────────────────────────────────────────────
	if os.Getenv("APP_ENV") != "production" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	// ── Config ──────────────────────────────────────────────────────────
	cfg := config.Load()
	log.Info().Str("env", cfg.AppEnv).Str("port", cfg.Port).Msg("Starting OmahKu API")

	// ── Database ────────────────────────────────────────────────────────
	pool, err := database.NewPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer pool.Close()

	queries := database.New(pool)

	// ── Fiber App ───────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		AppName:        "OmahKu API",
		ErrorHandler:   handler.ErrorHandler,
		ReadBufferSize: 32 * 1024,         // 32KB to allow large cookies and auth headers
		BodyLimit:      20 * 1024 * 1024,  // 20MB max body size
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(helmet.New())
	allowCredentials := cfg.CorsOrigins != "*"
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CorsOrigins,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
		AllowCredentials: allowCredentials,
	}))
	app.Use(middleware.RequestLogger())

	// ── Health Check ────────────────────────────────────────────────────
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "omahku-api",
		})
	})

	// ── Public Routes (no auth) ─────────────────────────────────────────
	public := app.Group("/api")
	handler.RegisterWebhookRoutes(public, queries, cfg)
	handler.RegisterICalRoutes(public, queries)
	handler.RegisterCronRoutes(public, queries, cfg)

	// ── Protected Routes (auth required) ────────────────────────────────
	api := app.Group("/api", middleware.Auth(cfg, queries))

	handler.RegisterDashboardRoutes(api, queries)
	handler.RegisterTransactionRoutes(api, queries)
	handler.RegisterWalletRoutes(api, queries)
	handler.RegisterCategoryRoutes(api, queries)
	handler.RegisterBudgetRoutes(api, queries)
	handler.RegisterBillRoutes(api, queries)
	handler.RegisterSavingsRoutes(api, queries)
	handler.RegisterShoppingRoutes(api, queries)
	handler.RegisterTaskRoutes(api, queries)
	handler.RegisterReminderRoutes(api, queries)
	handler.RegisterAssetRoutes(api, queries)
	handler.RegisterKondanganRoutes(api, queries)
	handler.RegisterVaultRoutes(api, queries)
	handler.RegisterNotificationRoutes(api, queries)
	handler.RegisterMealRoutes(api, queries)
	handler.RegisterExportRoutes(api, queries)
	handler.RegisterReceiptRoutes(api, queries, cfg)

	// ── Graceful Shutdown ───────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Fatal().Err(err).Msg("Server failed")
		}
	}()

	<-quit
	log.Info().Msg("Shutting down server...")
	_ = app.Shutdown()
	fmt.Println("Server stopped gracefully")
}
