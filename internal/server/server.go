package server

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"danlebrown.github.com/go-project-preview-example/internal/config"
	"danlebrown.github.com/go-project-preview-example/internal/handlers"
)

// Run creates a Gin engine, registers routes, and starts the HTTP server.
func Run(cfg *config.Config, pool *pgxpool.Pool, redisClient *redis.Client) error {
	r := gin.Default()

	handlers.Health(r)
	handlers.Ready(r, pool, redisClient)
	handlers.Demo(r, pool, redisClient)

	return r.Run(":" + cfg.Port)
}
