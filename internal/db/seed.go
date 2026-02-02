package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultAdminEmail = "admin@example.com"

// SeedAdmin inserts one admin row if not already present (idempotent).
func SeedAdmin(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx,
		`INSERT INTO admins (email) VALUES ($1) ON CONFLICT (email) DO NOTHING`,
		defaultAdminEmail,
	)
	return err
}
