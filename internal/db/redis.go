package db

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// NewRedis creates a Redis client from url (e.g. redis://localhost:6379).
func NewRedis(url string) (*redis.Client, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(opt)
	if err := client.Ping(context.Background()).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}
	return client, nil
}
