package database

import (
	"github.com/redis/go-redis/v9"
	"nongma-connect.com/api_v2/internal/infrastructure/config"
)

func NewRedisClient(cfg *config.Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     cfg.REDIS_URL,
		Password: cfg.REDIS_PASSWORD,
		DB:       cfg.REDIS_DB,
	})
}
