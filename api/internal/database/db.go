package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

// NewPool creates a new pgx connection pool to the PostgreSQL database.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database URL: %w", err)
	}

	// Supabase PgBouncer (port 6543) compatibility:
	// Use simple protocol to prevent "prepared statement does not exist" in transaction pooling
	config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	// Optimal pool settings for Supabase free tier
	config.MaxConns = 10
	config.MinConns = 2

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Verify connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	log.Info().Int32("maxConns", config.MaxConns).Msg("Database pool connected")
	return pool, nil
}

// Queries wraps the pgx pool for use by handlers.
// This will be replaced by sqlc-generated code once queries are defined.
type Queries struct {
	pool *pgxpool.Pool
}

// New creates a new Queries instance.
func New(pool *pgxpool.Pool) *Queries {
	return &Queries{pool: pool}
}

// Pool returns the underlying connection pool (for transactions, raw queries).
func (q *Queries) Pool() *pgxpool.Pool {
	return q.pool
}
