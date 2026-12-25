package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

// Cache keeps JSON encoded values of type T. Callers that share a load receive the same value,
// so they must not modify it.
type Cache[T any] struct {
	rdb     *redis.Client
	ttl     time.Duration
	flights singleflight.Group
	name    string
}

// New returns a cache whose entries live for ttl, give or take a tenth.
func New[T any](rdb *redis.Client, ttl time.Duration) *Cache[T] {
	return &Cache[T]{rdb: rdb, ttl: ttl, name: "default"}
}

// Named sets the name the cache reports under, one of a fixed set. It returns c.
func (c *Cache[T]) Named(name string) *Cache[T] {
	c.name = name
	return c
}

// Get returns the cached value of key, or the result of load. Errors of load are returned as
// they are and are not cached. load gets a context that the caller cannot cancel, because other
// callers may be waiting for the same result.
func (c *Cache[T]) Get(ctx context.Context, key string, load func(context.Context) (T, error)) (T, error) {
	var zero T
	bounded, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	raw, err := c.rdb.Get(bounded, key).Result()
	if value, ok := decode[T](raw); err == nil && ok {
		c.count(ctx, "hit")
		return value, nil
	}
	if ctx.Err() != nil {
		return zero, ctx.Err()
	}
	available := err == nil || errors.Is(err, redis.Nil)
	if available {
		c.count(ctx, "miss")
	} else {
		c.count(ctx, "error")
		warn(ctx, "get", err)
	}
	// raw is empty on a miss, and otherwise a value that cannot be decoded.
	return c.share(ctx, key, raw, available, load)
}

func decode[T any](raw string) (value T, ok bool) {
	return value, json.Unmarshal([]byte(raw), &value) == nil
}
