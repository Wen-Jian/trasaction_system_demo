package redis

import (
	"context"
	"time"

	redisclient "github.com/go-redis/redis/v8"
)

type RedisClient struct {
	client *redisclient.Client
}

func ProvideRedisClient() *RedisClient {
	return &RedisClient{
		client: redisclient.NewClient(&redisclient.Options{
			// TODO: use env instead
			Addr: "localhost:6379",
		}),
	}
}

func (r *RedisClient) SetNx(ctx context.Context, key string) (bool, error) {
	return r.client.SetNX(ctx, key, 1, 5*time.Minute).Result()
}

// unlock Nx
func (r *RedisClient) Del(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}
