package cache

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"
)

// loadTimeout bounds a shared load, which no single caller can cancel.
const loadTimeout = 2 * time.Second

// Share runs load without the cache. Concurrent callers of this process with the same key get one
// result, so it keeps the source from being flooded while Redis is down.
func (c *Cache[T]) Share(ctx context.Context, key string, load func(context.Context) (T, error)) (T, error) {
	// Callers come here when they could not use Redis.
	c.count(ctx, "error")
	return c.share(ctx, key, "", false, load)
}

// share joins the callers of this process that miss the same key.
func (c *Cache[T]) share(ctx context.Context, key, corrupt string, available bool,
	load func(context.Context) (T, error),
) (T, error) {
	result := c.flights.DoChan(key, func() (value any, err error) {
		shared, cancel := context.WithTimeout(context.WithoutCancel(ctx), loadTimeout)
		defer cancel()
		// A panic here would otherwise end the process: no caller's recover can reach it.
		defer func() {
			if cause := recover(); cause != nil {
				slog.ErrorContext(shared, "cache load panicked", "cause", cause, "stack", string(debug.Stack()))
				err = fmt.Errorf("load panicked: %v", cause)
			}
		}()
		if !available {
			return load(shared)
		}
		return c.fill(shared, key, corrupt, load)
	})
	var zero T
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case done := <-result:
		if done.Err != nil {
			return zero, done.Err
		}
		return done.Val.(T), nil
	}
}
