package cache

import (
	"context"
	"fmt"
)

// Invalidate removes keys after their source changed. A load that is already running cannot
// store its result, and callers of this process that arrive from now on do not join it.
func (c *Cache[T]) Invalidate(ctx context.Context, keys ...string) error {
	all := make([]string, 0, 2*len(keys))
	for _, key := range keys {
		all = append(all, key, lockKey(key))
	}
	ctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	// Value and lock go in one command, so no loader can write in between.
	err := c.rdb.Del(ctx, all...).Err()
	for _, key := range keys {
		c.flights.Forget(key)
	}
	if err != nil {
		return fmt.Errorf("invalidate: %w", err)
	}
	return nil
}
