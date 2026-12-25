package events

import (
	"context"
	"slices"

	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"distributed-systems/platform/libs/go/telemetry"
)

const traceHeader = "traceparent"

// startSends starts the producer span of each event, as a child of the trace that caused it, and
// puts that span in the header of its record so that consumers continue from it. With telemetry
// off the header stays as the event had it.
func startSends(ctx context.Context, events []Event, records []*kgo.Record) []trace.Span {
	spans := make([]trace.Span, len(events))
	for i, event := range events {
		cause := propagation.TraceContext{}.Extract(trace.ContextWithSpanContext(ctx, trace.SpanContext{}),
			propagation.MapCarrier{traceHeader: event.Traceparent})
		sending, span := telemetry.StartSend(cause, "kafka", event.Topic, event.ID.String())
		spans[i] = span
		carrier := propagation.MapCarrier{}
		propagation.TraceContext{}.Inject(sending, carrier)
		if header := carrier.Get(traceHeader); header != "" {
			records[i].Headers = append(slices.DeleteFunc(records[i].Headers, func(h kgo.RecordHeader) bool {
				return h.Key == traceHeader
			}), kgo.RecordHeader{Key: traceHeader, Value: []byte(header)})
		}
	}
	return spans
}

// endSends ends the spans, marking those of the events that were not acknowledged.
func endSends(spans []trace.Span, acknowledged int, err error) {
	for i, span := range spans {
		if err != nil && i >= acknowledged {
			telemetry.Fail(span, err)
		}
		span.End()
	}
}
