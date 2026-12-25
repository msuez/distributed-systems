package events

import (
	"testing"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	identityv1 "distributed-systems/platform/libs/go/gen/identity/v1"
	"distributed-systems/platform/libs/go/telemetry/telemetrytest"
)

func TestEveryPublishedEventIsASpanOfTheTraceThatCausedIt(t *testing.T) {
	recording := telemetrytest.Record(t)
	client, err := Connect("127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	id := uuid.Must(uuid.NewV7())
	_, err = client.Publish(t.Context(), Event{
		Topic: UserRegistered, Key: "user-key", ID: id, Body: &identityv1.UserRegistered{},
		Traceparent: "00-ab000000000000000000000000000000-cd00000000000000-01",
	})
	if err == nil {
		t.Fatal("published without a broker")
	}
	span := recording.Span(t, "publish "+UserRegistered)
	if span.SpanKind() != trace.SpanKindProducer || span.Parent().SpanID() != (trace.SpanID{0xcd}) ||
		span.Status().Code != codes.Error {
		t.Errorf("kind %v, parent %v, status %+v", span.SpanKind(), span.Parent(), span.Status())
	}
	got := telemetrytest.Attributes(span)
	for key, want := range map[string]string{
		"messaging.system": "kafka", "messaging.destination.name": UserRegistered,
		"messaging.operation.type": "send", "messaging.message.id": id.String(),
	} {
		if got[key] != want {
			t.Errorf("%s = %q, want %q", key, got[key], want)
		}
	}
}
