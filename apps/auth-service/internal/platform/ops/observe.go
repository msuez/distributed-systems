package ops

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const scope = "distributed-systems/ops"

// observe traces and measures the requests of one route. Only the route's template is recorded,
// never the path or the query that was asked for.
func observe(route string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		method := attribute.String("http.request.method", c.Request.Method)
		named := attribute.String("http.route", route)
		parent := propagation.TraceContext{}.Extract(c.Request.Context(), propagation.HeaderCarrier(c.Request.Header))
		ctx, span := otel.Tracer(scope).Start(parent, c.Request.Method+" "+route,
			trace.WithSpanKind(trace.SpanKindServer), trace.WithAttributes(method, named))
		defer span.End()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
		status := attribute.Int("http.response.status_code", c.Writer.Status())
		span.SetAttributes(status)
		if c.Writer.Status() >= 500 {
			span.SetStatus(codes.Error, "")
		}
		duration, _ := otel.Meter(scope).Float64Histogram("http.server.request.duration", metric.WithUnit("s"),
			metric.WithExplicitBucketBoundaries(0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1, 2.5, 5, 7.5, 10))
		duration.Record(ctx, time.Since(start).Seconds(), metric.WithAttributes(method, named, status))
	}
}
