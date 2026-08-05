package cache

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	logger *slog.Logger

	Client         *redis.Client
	timeoutSeconds int
}

func NewRedisClient(
	logger *slog.Logger,
	host string,
	port int,
	password string,
	timeoutSeconds int,
) *RedisClient {
	client := redis.NewClient(
		&redis.Options{
			Addr:     fmt.Sprintf("%s:%d", host, port),
			Password: password,
			DB:       0,
			Protocol: 2,
		},
	)

	logger.Debug("start redis client")
	return &RedisClient{logger: logger, Client: client, timeoutSeconds: timeoutSeconds}
}

func (c *RedisClient) Close() {
	c.Client.Close()
	c.logger.Debug("Stop redis client")
}

func (c *RedisClient) Set(key string, value interface{}, ttlSeconds int) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.timeoutSeconds)*time.Second)
	defer cancel()
	err := c.Client.Set(ctx, key, value, time.Duration(ttlSeconds)*time.Second).Err()
	if err != nil {
		return err
	}
	return nil
}

func (c *RedisClient) Get(key string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.timeoutSeconds)*time.Second)
	defer cancel()
	value, err := c.Client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", ErrKeyNotFound
		}
		return "", err
	}
	return value, nil
}

func (c *RedisClient) Delete(key string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.timeoutSeconds)*time.Second)
	defer cancel()
	err := c.Client.Del(ctx, key).Err()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ErrKeyNotFound
		}
		return err
	}
	return nil
}
