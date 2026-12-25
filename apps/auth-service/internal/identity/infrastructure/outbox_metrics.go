package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

const (
	outboxTimeout = time.Second
	outboxState   = `SELECT count(*) AS depth, COALESCE(EXTRACT(EPOCH FROM now() - min(created_at)), 0) AS age FROM `
)

// outboxes are the tables that hold work waiting to leave.
var outboxes = []string{"outbox", "event_outbox", "recovery_requests"}

// ObserveOutboxes reports how much waits in each outbox and for how long, read when the metrics
// are collected. The returned function stops it, and must be called before db is closed.
func ObserveOutboxes(db *postgres.DB) (stop func(), err error) {
	meter := otel.Meter("distributed-systems/outbox")
	depth, depthErr := meter.Int64ObservableGauge("ds.outbox.depth", metric.WithUnit("{message}"))
	age, ageErr := meter.Float64ObservableGauge("ds.outbox.age", metric.WithUnit("s"))
	if err := errors.Join(depthErr, ageErr); err != nil {
		return nil, fmt.Errorf("outbox metrics: %w", err)
	}
	registration, err := meter.RegisterCallback(func(ctx context.Context, o metric.Observer) error {
		ctx, cancel := context.WithTimeout(ctx, outboxTimeout)
		defer cancel()
		for _, table := range outboxes {
			var state struct {
				Depth int64
				Age   float64
			}
			// The table names are the constants above.
			if err := db.From(ctx).Raw(outboxState + table).Scan(&state).Error; err != nil {
				return fmt.Errorf("observe %s: %w", table, err)
			}
			named := metric.WithAttributes(attribute.String("outbox", table))
			o.ObserveInt64(depth, state.Depth, named)
			o.ObserveFloat64(age, state.Age, named)
		}
		return nil
	}, depth, age)
	if err != nil {
		return nil, fmt.Errorf("outbox metrics: %w", err)
	}
	return func() { _ = registration.Unregister() }, nil
}
