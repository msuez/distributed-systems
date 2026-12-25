package cache

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// count records how a read ended: hit, miss or error.
func (c *Cache[T]) count(ctx context.Context, outcome string) {
	requests, _ := otel.Meter("distributed-systems/cache").Int64Counter("ds.cache.requests", metric.WithUnit("{request}"))
	requests.Add(ctx, 1, metric.WithAttributes(attribute.String("cache", c.name), attribute.String("outcome", outcome)))
}
