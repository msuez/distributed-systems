package messaging

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"
)

const (
	reconnectInitial = 100 * time.Millisecond
	reconnectMax     = 10 * time.Second
)

// Consume handles the commands of this service, one handler per command key, until ctx ends.
// It reconnects for as long as it takes. When ctx ends it stops taking messages and waits for
// the running handlers. It fails only when a key is not a command of this service.
func (c *Client) Consume(ctx context.Context, handlers map[string]Handler) error {
	for key := range handlers {
		if target, _, err := c.lookup(key); err != nil || target != c.service {
			return fmt.Errorf("messaging: %q is not a command of %s", key, c.service)
		}
	}
	delay := reconnectInitial
	for ctx.Err() == nil {
		consuming, err := c.session(ctx, handlers)
		if consuming {
			delay = reconnectInitial
		}
		if ctx.Err() != nil {
			break
		}
		slog.WarnContext(ctx, "consumer disconnected", "queue", commandQueue(c.service), "error", err)
		select {
		case <-ctx.Done():
		case <-time.After(jittered(delay)):
		}
		delay = min(delay*2, reconnectMax)
	}
	return nil
}

// jittered keeps replicas that lost the broker together from coming back together.
func jittered(delay time.Duration) time.Duration {
	return delay/2 + rand.N(delay/2+1) //nolint:gosec // jitter needs no secrecy
}
