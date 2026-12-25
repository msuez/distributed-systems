package infrastructure

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"time"
)

const (
	relayInterval   = 250 * time.Millisecond
	relayMaxBackoff = 5 * time.Second
)

// Run drains the outbox until ctx ends. It backs off while the broker or the database fails.
func (r Relay) Run(ctx context.Context) error {
	backoff := relayInterval
	for {
		published, err := r.Drain(ctx)
		if ctx.Err() != nil {
			return nil
		}
		wait := relayInterval
		switch {
		case err != nil:
			slog.ErrorContext(ctx, "outbox not relayed", "error", err)
			// Jitter keeps the replicas from returning together.
			wait = backoff/2 + rand.N(backoff/2) //nolint:gosec // jitter needs no secrecy
			backoff = min(backoff*2, relayMaxBackoff)
		case published == batchSize:
			wait, backoff = 0, relayInterval
		default:
			backoff = relayInterval
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(wait):
		}
	}
}
