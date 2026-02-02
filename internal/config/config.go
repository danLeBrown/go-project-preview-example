package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds application configuration from environment.
type Config struct {
	Port        string
	DatabaseURL string
	RedisURL    string
}

// Load reads .env (if present) and builds Config from environment variables.
func Load() (*Config, error) {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return &Config{
		Port:        port,
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),
	}, nil
}
