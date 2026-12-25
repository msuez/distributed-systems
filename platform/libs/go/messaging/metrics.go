package messaging

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// How a message was settled.
const (
	outcomeOK    = "ok"
	outcomeRetry = "retry"
	outcomeDead  = "dead"
)

// measure counts one delivery of key. Creating an instrument again returns the same one.
func measure(ctx context.Context, key, outcome string, took time.Duration) {
	meter := otel.Meter("distributed-systems/messaging")
	// An error leaves an instrument that does nothing, which is what a failure here should cost.
	processed, _ := meter.Int64Counter("ds.messages.processed", metric.WithUnit("{message}"))
	duration, _ := meter.Float64Histogram("ds.message.duration", metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1, 2.5, 5, 7.5, 10))
	named := attribute.String("key", key)
	processed.Add(ctx, 1, metric.WithAttributes(named, attribute.String("outcome", outcome)))
	duration.Record(ctx, took.Seconds(), metric.WithAttributes(named))
}
