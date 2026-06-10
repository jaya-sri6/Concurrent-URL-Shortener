package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"urlshortener/backend/models"
)

const urlCachePrefix = "url:"

type RedisCache struct {
	client *redis.Client
}

func NewRedisClient(addr, password string, db int) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{Addr: addr, Password: password, DB: db})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	return client, nil
}

func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

func (c *RedisCache) SetURL(ctx context.Context, url *models.URL, ttl time.Duration) error {
	err := c.client.HSet(ctx, cacheKey(url.ShortCode), map[string]interface{}{
		"original_url": url.OriginalURL,
		"short_code":   url.ShortCode,
		"expires_at":   func() int64 {
			if url.ExpiresAt == nil {
				return 0
			}
			return url.ExpiresAt.Unix()
		}(),
	}).Err()
	if err != nil {
		return err
	}
	if ttl > 0 {
		return c.client.Expire(ctx, cacheKey(url.ShortCode), ttl).Err()
	}
	return nil
}

func (c *RedisCache) GetURL(ctx context.Context, shortCode string) (*models.URL, error) {
	values, err := c.client.HGetAll(ctx, cacheKey(shortCode)).Result()
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, redis.Nil
	}

	return &models.URL{
		ShortCode:  values["short_code"],
		OriginalURL: values["original_url"],
	}, nil
}

func (c *RedisCache) DeleteURL(ctx context.Context, shortCode string) error {
	return c.client.Del(ctx, cacheKey(shortCode)).Err()
}

func cacheKey(shortCode string) string {
	return urlCachePrefix + shortCode
}
