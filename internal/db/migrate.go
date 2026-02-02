package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

const initSchemaSQL = `
CREATE TABLE IF NOT EXISTS admins (
    id         SERIAL PRIMARY KEY,
    email      VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
`

// InitSchema runs the initial schema (idempotent).
func InitSchema(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, initSchemaSQL)
	return err
}
