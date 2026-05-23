package database

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisHelper struct {
	client *redis.Client
}

func NewRedisHelper(client *redis.Client) *RedisHelper {
	return &RedisHelper{client: client}
}

func (h *RedisHelper) Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return h.client.Set(ctx, key, data, expiration).Err()
}

func (h *RedisHelper) Get(ctx context.Context, key string, dest any) error {
	data, err := h.client.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

func (h *RedisHelper) Delete(ctx context.Context, key string) error {
	return h.client.Del(ctx, key).Err()
}
