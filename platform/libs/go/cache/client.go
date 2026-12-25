// Package cache is a cache-aside layer over Redis. Redis is an optimisation: when it fails,
// callers read the source instead.
package cache

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

// opTimeout bounds one Redis command, including the wait for a connection.
const opTimeout = 150 * time.Millisecond

// Open returns a client that gives up quickly and never retries. It does not connect.
func Open(url string) (*redis.Client, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		// The parse error may quote the URL, and a URL may carry a password.
		return nil, fmt.Errorf("redis URL is not valid")
	}
	options.DialTimeout, options.ReadTimeout, options.WriteTimeout = opTimeout, opTimeout, opTimeout
	options.PoolTimeout = opTimeout
	options.ContextTimeoutEnabled = true
	options.MaxRetries = -1
	options.DialerRetries = 1
	// Optional handshake commands only delay the fallback when the server hangs.
	options.DisableIdentity = true
	options.MaintNotificationsConfig = &maintnotifications.Config{Mode: maintnotifications.ModeDisabled}
	client := redis.NewClient(options)
	client.AddHook(tracing{})
	return client, nil
}

// warn logs a Redis failure without keys or values.
func warn(ctx context.Context, operation string, err error) {
	slog.WarnContext(ctx, "cache unavailable", "operation", operation, "error", err)
}
