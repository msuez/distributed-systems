package postgres

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"distributed-systems/platform/libs/go/telemetry"
)

type spanKey struct{}

// tracer makes a span of each statement of a traced call, so that polling and health checks make
// none. It records the text as sent to the server, with placeholders: never the arguments, nor the
// message of an error, which can quote them.
type tracer struct{}

// TraceQueryStart implements pgx.QueryTracer.
func (tracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if !trace.SpanContextFromContext(ctx).IsValid() {
		return ctx
	}
	verb := "SQL"
	if words := strings.Fields(data.SQL); len(words) > 0 {
		verb = strings.ToUpper(words[0])
	}
	ctx, span := otel.Tracer("distributed-systems/postgres").Start(ctx, verb,
		trace.WithSpanKind(trace.SpanKindClient), trace.WithAttributes(
			attribute.String("db.system.name", "postgresql"), attribute.String("db.query.text", data.SQL)))
	return context.WithValue(ctx, spanKey{}, span)
}

// TraceQueryEnd implements pgx.QueryTracer.
func (tracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	span, ok := ctx.Value(spanKey{}).(trace.Span)
	if !ok {
		return
	}
	if data.Err != nil {
		telemetry.Fail(span, data.Err)
	}
	span.End()
}
