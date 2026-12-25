package cache

import (
	"context"
	"crypto/rand"
	"encoding/json"
	mathrand "math/rand/v2"
	"time"
)

const (
	// lockTTL frees the lock of a holder that died.
	lockTTL = loadTimeout
	// lockWait is how long others wait for the holder before they read the source themselves.
	lockWait     = 300 * time.Millisecond
	pollInterval = 20 * time.Millisecond
)

func lockKey(key string) string { return key + ":lock" }

// fill loads a missing key once across processes. Only the owner of the lock stores the value.
func (c *Cache[T]) fill(ctx context.Context, key, corrupt string, load func(context.Context) (T, error)) (T, error) {
	token := rand.Text()
	for deadline := time.Now().Add(lockWait); time.Now().Before(deadline); {
		reply, err := c.run(ctx, claim, key, token, lockTTL.Milliseconds(), corrupt)
		if err != nil {
			warn(ctx, "lock", err)
			break
		}
		switch reply := reply.(type) {
		case string: // another holder has stored the value
			if value, ok := decode[T](reply); ok {
				return value, nil
			}
			corrupt = reply
			continue
		case int64:
			if reply == 1 {
				return c.loadAndStore(ctx, key, token, load)
			}
		}
		select {
		case <-ctx.Done():
			var zero T
			return zero, ctx.Err()
		case <-time.After(pollInterval):
		}
	}
	// Without the lock nothing is written: an invalidation could not stop a stale write.
	return load(ctx)
}

func (c *Cache[T]) loadAndStore(ctx context.Context, key, token string, load func(context.Context) (T, error)) (T, error) {
	value, err := load(ctx)
	// The lock is settled even when the load used up the whole deadline.
	ctx = context.WithoutCancel(ctx)
	if err == nil {
		raw, encodeErr := json.Marshal(value)
		if encodeErr == nil {
			// Jitter keeps entries written together from expiring together.
			ttl := c.ttl - c.ttl/10 + mathrand.N(c.ttl/5+1) //nolint:gosec // jitter needs no secrecy
			if _, storeErr := c.run(ctx, store, key, token, raw, ttl.Milliseconds()); storeErr != nil {
				warn(ctx, "store", storeErr)
			}
			return value, nil
		}
		warn(ctx, "encode", encodeErr)
	}
	if _, releaseErr := c.run(ctx, release, key, token); releaseErr != nil {
		warn(ctx, "release", releaseErr)
	}
	return value, err
}
