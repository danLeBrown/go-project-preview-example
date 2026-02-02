# Go Project Preview Example

Example Go API for preview environments. Uses Gin, PostgreSQL, and Redis with `.env` configuration.

## Prerequisites

- Go 1.23+
- Docker (for Postgres and Redis)

If dependencies are missing, run `go mod tidy` (or `go mod download`) to populate `go.sum`.

## Run

1. Copy env and start dependencies:

   ```bash
   cp .env.example .env
   docker compose up -d
   ```

2. Start the server:

   ```bash
   go run ./cmd/server
   ```

The app runs migrations and seeds an admin on startup. Default port is 8080.

## Endpoints

| Method | Path           | Description                          |
|--------|----------------|--------------------------------------|
| GET    | /health        | Liveness; returns `{"status":"ok"}`  |
| GET    | /ready         | Readiness; checks Postgres and Redis |
| GET    | /api/admins    | Admin count from Postgres            |
| GET    | /api/stats     | Visit counter from Redis             |

## Migrations

Schema is applied automatically on startup. The same SQL lives in `migrations/001_init.sql` for tools that run migrations separately.

## Configuration

See `.env.example`. Required:

- `PORT` – HTTP port (default 8080)
- `DATABASE_URL` – Postgres connection string
- `REDIS_URL` – Redis connection string (e.g. `redis://localhost:6379`)
