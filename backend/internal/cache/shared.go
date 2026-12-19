package cache

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"go-service-template/internal/logging"

	"github.com/redis/go-redis/v9"
)

// Share switches this cache to a dedicated Valkey namespace before serving.
// Changing the generation invalidates all pages without scanning keys.
func (c *TTL[K, V]) Share(db *redis.Client, namespace string) {
	c.db = db
	c.prefix = "prodhugs:cache:" + namespace + ":"
}

func (c *TTL[K, V]) Load(ctx context.Context, key K, fetch func() (V, error)) (V, error) {
	if c.db == nil {
		if value, ok := c.Get(key); ok {
			return value, nil
		}
		value, err := fetch()
		if err == nil {
			c.Set(key, value)
		}
		return value, err
	}
	gen, err := c.db.Get(ctx, c.prefix+"generation").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return fetch()
	}
	k := c.prefix + gen + ":" + string(key)
	var value V
	if raw, err := c.db.Get(ctx, k).Bytes(); err == nil && json.Unmarshal(raw, &value) == nil {
		return value, nil
	}
	value, err = fetch()
	if err == nil {
		if data, e := json.Marshal(value); e == nil {
			c.db.Set(ctx, k, data, c.ttl)
		}
	}
	return value, err
}

func (c *TTL[K, V]) Clear(ctx context.Context) {
	if c.db == nil {
		c.InvalidateAll()
		return
	}
	if err := c.db.Incr(ctx, c.prefix+"generation").Err(); err != nil {
		slog.Warn("cache invalidation failed", "component", "cache", "error_kind", logging.ErrorKind(err))
	}
}
