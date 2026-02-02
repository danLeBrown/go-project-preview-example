package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const visitCountKey = "demo:visit_count"

// Demo registers demo endpoints: GET /api/admins and GET /api/stats.
func Demo(r *gin.Engine, pool *pgxpool.Pool, redisClient *redis.Client) {
	r.GET("/api/admins", func(c *gin.Context) {
		ctx := c.Request.Context()
		var count int
		err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM admins").Scan(&count)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"count": count})
	})

	r.GET("/api/stats", func(c *gin.Context) {
		ctx := c.Request.Context()
		n, err := redisClient.Incr(ctx, visitCountKey).Result()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"visits": n})
	})
}
