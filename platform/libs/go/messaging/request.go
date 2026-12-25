package messaging

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/protobuf/proto"

	"distributed-systems/platform/libs/go/telemetry"
)

// AsyncRequest sends the command key with body and returns once the broker confirmed it. The
// trace of ctx travels with it. A zero messageID creates one; a caller that may send the same
// command again passes its own UUIDv7, so that the consumer can tell it is the same.
func (c *Client) AsyncRequest(ctx context.Context, key string, body proto.Message, messageID uuid.UUID) error {
	target, input, err := c.lookup(key)
	if err != nil {
		return fmt.Errorf("messaging: %w", err)
	}
	if got := body.ProtoReflect().Descriptor().FullName(); got != input.FullName() {
		return fmt.Errorf("messaging: %s takes %s, not %s", key, input.FullName(), got)
	}
	if messageID == uuid.Nil {
		if messageID, err = uuid.NewV7(); err != nil {
			return fmt.Errorf("messaging: create message id: %w", err)
		}
	}
	if messageID.Version() != 7 {
		return fmt.Errorf("messaging: message id %s is not a UUIDv7", messageID)
	}
	encoded, err := proto.Marshal(body)
	if err != nil {
		return fmt.Errorf("messaging: encode %s: %w", key, err)
	}
	ctx, span := telemetry.StartSend(ctx, "rabbitmq", key, messageID.String())
	defer span.End()
	trace := propagation.MapCarrier{}
	propagation.TraceContext{}.Inject(ctx, trace)
	headers := amqp.Table{}
	for name, value := range trace {
		// Only traceparent is part of the protocol.
		if name == traceHeader {
			headers[name] = value
		}
	}
	err = c.publisher.publish(ctx, target, commandQueue(target), amqp.Publishing{
		Headers: headers, ContentType: contentType, DeliveryMode: amqp.Persistent,
		Type: key, MessageId: messageID.String(), Body: encoded,
	})
	if err != nil {
		telemetry.Fail(span, err)
	}
	return err
}
