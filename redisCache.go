package main

import (
	"context"

	"github.com/redis/go-redis/v9"
)

var ctx context.Context = context.Background()

type RedisClient struct {
	conn *redis.Client
}

func NewRedisClient(r *redis.Client) *RedisClient {
	return &RedisClient{
		conn: r,
	}
}

func (r *RedisClient) Get(key string) (string, error) {
	return r.conn.Get(ctx, key).Result()
}
func (r *RedisClient) Set(key string, value string) error {
	err := r.conn.Set(ctx, key, value, 0).Err()
	if err != nil {
		return err
	}
	return nil
}
