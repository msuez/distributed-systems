package main

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"distributed-systems/platform/libs/go/telemetry"
)

// startMetrics exports ds.logs.dropped when there is a collector. Only metrics: the sidecar's own
// logs stay on standard error, or a failing export would feed itself.
func startMetrics(ctx context.Context, dropped func() map[string]int64) (flush func(context.Context), err error) {
	flush, err = telemetry.StartMetrics(ctx)
	if err != nil {
		slog.WarnContext(ctx, "metrics are off", "error", err)
		return flush, nil
	}
	_, err = otel.Meter("distributed-systems/logger-sidecar").Int64ObservableCounter("ds.logs.dropped",
		metric.WithUnit("{record}"),
		metric.WithInt64Callback(func(_ context.Context, o metric.Int64Observer) error {
			for reason, records := range dropped() {
				o.Observe(records, metric.WithAttributes(attribute.String("reason", reason)))
			}
			return nil
		}))
	return flush, err
}
