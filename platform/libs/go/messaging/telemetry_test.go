package messaging

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	"distributed-systems/platform/libs/go/telemetry/telemetrytest"
)

const (
	replyKey = "auth:contact-created"
	parent   = "00-ab000000000000000000000000000000-cd00000000000000-01"
)

type settled struct{ acks, rejects, nacks int }

func (s *settled) Ack(uint64, bool) error        { s.acks++; return nil }
func (s *settled) Nack(uint64, bool, bool) error { s.nacks++; return nil }
func (s *settled) Reject(uint64, bool) error     { s.rejects++; return nil }

func delivery(t *testing.T, attempt string) amqp.Delivery {
	t.Helper()
	body, err := proto.Marshal(&authv1.ContactCreatedRequest{UserId: "u"})
	if err != nil {
		t.Fatal(err)
	}
	return amqp.Delivery{
		Type: replyKey, MessageId: uuid.Must(uuid.NewV7()).String(), Body: body, Acknowledger: &settled{},
		Headers: amqp.Table{traceHeader: parent, attemptHeader: attempt},
	}
}

func consume(t *testing.T, d amqp.Delivery, failure error) {
	t.Helper()
	c, err := Connect("amqp://127.0.0.1:1", "auth")
	if err != nil {
		t.Fatal(err)
	}
	// A closed client cannot publish a retry, which leaves the broker out of this test.
	c.Close()
	c.process(t.Context(), map[string]Handler{replyKey: func(ctx context.Context, _ uuid.UUID, _ proto.Message) error {
		if !trace.SpanContextFromContext(ctx).IsValid() {
			t.Error("the handler has no span")
		}
		return failure
	}}, d)
}

func TestAHandledMessageContinuesTheProducersTrace(t *testing.T) {
	recording := telemetrytest.Record(t)
	d := delivery(t, "")
	consume(t, d, nil)
	span := recording.Span(t, "process "+replyKey)
	if span.SpanKind() != trace.SpanKindConsumer || span.Parent().SpanID() != (trace.SpanID{0xcd}) ||
		span.SpanContext().TraceID() != (trace.TraceID{0xab}) {
		t.Errorf("kind %v, parent %v", span.SpanKind(), span.Parent())
	}
	got := telemetrytest.Attributes(span)
	for key, want := range map[string]string{
		"messaging.system": "rabbitmq", "messaging.destination.name": replyKey,
		"messaging.operation.type": "process", "messaging.message.id": d.MessageId, "ds.attempt": "0",
	} {
		if got[key] != want {
			t.Errorf("%s = %q, want %q", key, got[key], want)
		}
	}
	if n := recording.Points(t, "ds.messages.processed")["key="+replyKey+",outcome=ok"]; n != 1 {
		t.Errorf("processed %v", recording.Points(t, "ds.messages.processed"))
	}
	if n := recording.Points(t, "ds.message.duration")["key="+replyKey]; n != 1 {
		t.Errorf("duration %v", recording.Points(t, "ds.message.duration"))
	}
}

func TestAFailedMessageRecordsTheClassOfTheErrorOnly(t *testing.T) {
	for attempt, outcome := range map[string]string{"0": "retry", "3": "dead"} {
		recording := telemetrytest.Record(t)
		consume(t, delivery(t, attempt), errors.New("no contact for ada@example.com"))
		span := recording.Span(t, "process "+replyKey)
		if span.Status().Code != codes.Error || span.Status().Description != "*errors.errorString" {
			t.Errorf("status %+v", span.Status())
		}
		if got := telemetrytest.Attributes(span)["ds.attempt"]; got != attempt {
			t.Errorf("ds.attempt %q", got)
		}
		if n := recording.Points(t, "ds.messages.processed")["key="+replyKey+",outcome="+outcome]; n != 1 {
			t.Errorf("attempt %s: %v", attempt, recording.Points(t, "ds.messages.processed"))
		}
		if strings.Contains(recording.Dump(t), "ada@") {
			t.Error("the message of the error was recorded")
		}
	}
}

func TestAnUnknownTypeIsDeadAndNotNamedAfterTheMessage(t *testing.T) {
	recording := telemetrytest.Record(t)
	d := delivery(t, "")
	d.Type = "attacker-chosen"
	consume(t, d, nil)
	recording.Span(t, "process unknown")
	if n := recording.Points(t, "ds.messages.processed")["key=unknown,outcome=dead"]; n != 1 {
		t.Errorf("processed %v", recording.Points(t, "ds.messages.processed"))
	}
}

func TestAMessageIDThatIsNotAUUIDIsNotRecorded(t *testing.T) {
	recording := telemetrytest.Record(t)
	d := delivery(t, "")
	d.MessageId = "Ada Lovelace"
	consume(t, d, nil)
	if got, set := telemetrytest.Attributes(recording.Span(t, "process "+replyKey))["messaging.message.id"]; set {
		t.Errorf("recorded %q", got)
	}
}

func TestAPublishIsASpanOfTheCallersTraceEvenWhenItFails(t *testing.T) {
	recording := telemetrytest.Record(t)
	c, err := Connect("amqp://127.0.0.1:1", "auth")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx := trace.ContextWithSpanContext(t.Context(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{0xab}, SpanID: trace.SpanID{0xcd}, TraceFlags: trace.FlagsSampled,
	}))
	if err := c.AsyncRequest(ctx, replyKey, &authv1.ContactCreatedRequest{}, uuid.Nil); err == nil {
		t.Fatal("published without a broker")
	}
	span := recording.Span(t, "publish "+replyKey)
	if span.SpanKind() != trace.SpanKindProducer || span.Parent().SpanID() != (trace.SpanID{0xcd}) ||
		span.Status().Code != codes.Error {
		t.Errorf("kind %v, parent %v, status %+v", span.SpanKind(), span.Parent(), span.Status())
	}
	got := telemetrytest.Attributes(span)
	if got["messaging.system"] != "rabbitmq" || got["messaging.operation.type"] != "send" || got["messaging.message.id"] == "" {
		t.Errorf("attributes %v", got)
	}
}
