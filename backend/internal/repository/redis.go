package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var redisClient *redis.Client

func InitiateRedisConnection(redisURL string) error {
	parsedRedisURL, err := redis.ParseURL(redisURL)
	if err != nil {
		return fmt.Errorf("failed to parse Redis URL: %w", err)
	}
	redisClient = redis.NewClient(parsedRedisURL)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to ping Redis: %w", err)
	}
	return nil
}

func CloseRedisConnection() error {
	if redisClient != nil {
		return redisClient.Close()
	}
	return nil
}

func GetRedis() *redis.Client {
	return redisClient
}
