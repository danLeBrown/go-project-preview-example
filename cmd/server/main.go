package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"danlebrown.github.com/go-project-preview-example/internal/config"
	"danlebrown.github.com/go-project-preview-example/internal/db"
	"danlebrown.github.com/go-project-preview-example/internal/server"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	connectRetries = 30
	connectDelay   = 1 * time.Second
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	if cfg.RedisURL == "" {
		log.Fatal("REDIS_URL is required")
	}

	ctx := context.Background()

	var pool *pgxpool.Pool
	for attempt := 1; attempt <= connectRetries; attempt++ {
		var err error
		pool, err = db.NewPostgres(ctx, cfg.DatabaseURL)
		if err == nil {
			break
		}
		log.Printf("postgres: attempt %d/%d: %v", attempt, connectRetries, err)
		if attempt == connectRetries {
			log.Fatalf("postgres: gave up after %d attempts", connectRetries)
		}
		time.Sleep(connectDelay)
	}
	defer pool.Close()

	if err := db.InitSchema(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := db.SeedAdmin(ctx, pool); err != nil {
		log.Fatalf("seed: %v", err)
	}

	var redisClient *redis.Client
	for attempt := 1; attempt <= connectRetries; attempt++ {
		var err error
		redisClient, err = db.NewRedis(cfg.RedisURL)
		if err == nil {
			break
		}
		log.Printf("redis: attempt %d/%d: %v", attempt, connectRetries, err)
		if attempt == connectRetries {
			log.Fatalf("redis: gave up after %d attempts", connectRetries)
		}
		time.Sleep(connectDelay)
	}
	defer redisClient.Close()

	go func() {
		if err := server.Run(cfg, pool, redisClient); err != nil {
			log.Printf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down")
}
