package redis

import (
	"context"
	"time"
	"url-shortener/backend/internal/config"
	"url-shortener/backend/internal/constants"

	"github.com/redis/go-redis/v9"
)

var redisClient *redis.Client

const redisCacheKeyPrefix = "link:"

func InitiateRedisConnection(redisURL string) error {
	parsedRedisURL, err := redis.ParseURL(redisURL)
	if err != nil {
		return constants.ErrRedisParseURLFailed
	}
	redisClient = redis.NewClient(parsedRedisURL)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx).Err(); err != nil {
		return constants.ErrRedisPingFailed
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

func GetLinkURL(ctx context.Context, hash string) (string, error) {
	if redisClient == nil {
		return "", constants.ErrRedisNotInitialized
	}
	link, err := redisClient.Get(ctx, redisCacheKeyPrefix+hash).Result()
	if err != nil {
		if err == redis.Nil {
			return "", constants.ErrRedisLinkNotFound
		}
		return "", constants.ErrRedisGetFailed
	}
	return link, nil
}

func SetLinkURL(ctx context.Context, hash string, url string) error {
	if redisClient == nil {
		return constants.ErrRedisNotInitialized
	}
	ttl := time.Duration(config.ApplicationConfig.Redis.TTLInSeconds) * time.Second
	err := redisClient.Set(ctx, redisCacheKeyPrefix+hash, url, ttl).Err()
	if err != nil {
		return constants.ErrRedisSetFailed
	}
	return nil
}

func DeleteLinkURL(ctx context.Context, hash string) error {
	if redisClient == nil {
		return constants.ErrRedisNotInitialized
	}
	err := redisClient.Del(ctx, redisCacheKeyPrefix+hash).Err()
	if err != nil {
		return constants.ErrRedisDeleteFailed
	}
	return nil
}
