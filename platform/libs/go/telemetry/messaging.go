package telemetry

import (
	"context"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const messagingScope = "distributed-systems/messaging"

// StartSend starts the producer span of the message id sent to destination, a command key or a
// topic, on system.
func StartSend(ctx context.Context, system, destination, id string) (context.Context, trace.Span) {
	return startMessage(ctx, "publish", "send", trace.SpanKindProducer, system, destination, id)
}

// StartProcess starts the consumer span of a message, as a child of the trace ctx carries.
func StartProcess(ctx context.Context, system, destination, id string, attempt int) (context.Context, trace.Span) {
	return startMessage(ctx, "process", "process", trace.SpanKindConsumer, system, destination, id,
		attribute.Int("ds.attempt", attempt))
}

func startMessage(ctx context.Context, verb, operation string, kind trace.SpanKind, system, destination, id string,
	extra ...attribute.KeyValue,
) (context.Context, trace.Span) {
	// Whoever sent the message chose its id, so anything else could be personal data.
	if _, err := uuid.Parse(id); err == nil {
		extra = append(extra, attribute.String("messaging.message.id", id))
	}
	return otel.Tracer(messagingScope).Start(ctx, verb+" "+destination, trace.WithSpanKind(kind),
		trace.WithAttributes(append(extra,
			attribute.String("messaging.system", system),
			attribute.String("messaging.destination.name", destination),
			attribute.String("messaging.operation.type", operation))...))
}
