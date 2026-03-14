package cache

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/kev1nandreas/go-rest-api-template/env"
)

type Cache interface {
	Get(ctx context.Context, key string) *redis.StringCmd
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd
	Keys(context.Context, string) *redis.StringSliceCmd
	Del(context.Context, ...string) *redis.IntCmd
}

func NewRedisClient() *redis.Client {
	redisHost := env.GetEnvString("REDIS_HOST", "localhost")
	redisPort := env.GetEnvString("REDIS_PORT", "6379")
	redisPassword := env.GetEnvString("REDIS_PASSWORD", "")

	return redis.NewClient(&redis.Options{
		Addr:     redisHost + ":" + redisPort,
		Password: redisPassword,
		DB:       0,
	})
}
