package infrastructure

import "context"

// RecoveryWorker sends the queued links. Every replica runs one.
type RecoveryWorker struct {
	// Send handles one request and reports whether there was one.
	Send func(context.Context) (bool, error)
}

// Drain handles up to one batch of requests and returns how many.
func (w RecoveryWorker) Drain(ctx context.Context) (int, error) {
	for handled := range batchSize {
		if found, err := w.Send(ctx); err != nil || !found {
			return handled, err
		}
	}
	return batchSize, nil
}

// Run drains the queue until ctx ends.
func (w RecoveryWorker) Run(ctx context.Context) error {
	return relayUntil(ctx, "recovery_requests", w.Drain)
}
