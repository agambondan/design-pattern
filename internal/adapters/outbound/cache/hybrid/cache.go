package hybrid

import (
	"context"
	"time"

	port "github.com/agambondan/design-pattern/internal/port/pattern_lab_service"
)

type Cache struct {
	primary  port.CachePort
	fallback port.CachePort
}

func New(primary port.CachePort, fallback port.CachePort) *Cache {
	return &Cache{primary: primary, fallback: fallback}
}

func (c *Cache) Get(ctx context.Context, key string) (string, bool, error) {
	if c.primary != nil {
		value, found, err := c.primary.Get(ctx, key)
		if err == nil {
			if found {
				return value, true, nil
			}
		} else if c.fallback == nil {
			return "", false, nil
		}
	}
	if c.fallback == nil {
		return "", false, nil
	}
	return c.fallback.Get(ctx, key)
}

func (c *Cache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	if c.primary != nil {
		_ = c.primary.Set(ctx, key, value, ttl)
	}
	if c.fallback != nil {
		_ = c.fallback.Set(ctx, key, value, ttl)
	}
	return nil
}

func (c *Cache) Delete(ctx context.Context, key string) error {
	if c.primary != nil {
		_ = c.primary.Delete(ctx, key)
	}
	if c.fallback != nil {
		_ = c.fallback.Delete(ctx, key)
	}
	return nil
}

func (c *Cache) Close() error {
	if c.primary != nil {
		_ = c.primary.Close()
	}
	if c.fallback != nil {
		_ = c.fallback.Close()
	}
	return nil
}

func (c *Cache) Name() string { return "hybrid(redis->inmem)" }
