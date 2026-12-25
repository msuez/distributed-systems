package messaging

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoregistry"

	"distributed-systems/platform/libs/go/telemetry"
)

const (
	handlerTimeout = 10 * time.Second
	traceHeader    = "traceparent"
	attemptHeader  = "x-attempt"
	// requeuePause keeps a retry that cannot be published from spinning.
	requeuePause = time.Second
)

// process settles one delivery: acknowledged, sent to be retried, or dead-lettered.
func (c *Client) process(ctx context.Context, handlers map[string]Handler, d amqp.Delivery) {
	text, _ := d.Headers[attemptHeader].(string)
	attempt, _ := strconv.Atoi(text)
	log := slog.With("type", d.Type, "message_id", d.MessageId, "attempt", attempt)
	// A shutdown lets the handler finish.
	ctx = context.WithoutCancel(ctx)
	if parent, ok := d.Headers[traceHeader].(string); ok {
		ctx = propagation.TraceContext{}.Extract(ctx, propagation.MapCarrier{traceHeader: parent})
	}
	// Only the keys handled here name spans and metrics: the sender chooses the type.
	key := "unknown"
	if _, known := handlers[d.Type]; known {
		key = d.Type
	}
	ctx, span := telemetry.StartProcess(ctx, "rabbitmq", key, d.MessageId, max(attempt, 0))
	outcome, took := outcomeOK, time.Duration(0)
	defer func() {
		measure(ctx, key, outcome, took)
		span.End()
	}()
	handle, id, body, err := c.decode(handlers, d)
	if err != nil {
		outcome = outcomeDead
		telemetry.Fail(span, err)
		log.ErrorContext(ctx, "message cannot be processed", "error", err)
		settle(ctx, log, d.Reject(false))
		return
	}
	start := time.Now()
	err = run(ctx, handle, id, body)
	took = time.Since(start)
	if err != nil {
		telemetry.Fail(span, err)
	}
	switch {
	case err == nil:
		settle(ctx, log, d.Ack(false))
	case attempt >= len(c.delays):
		outcome = outcomeDead
		log.ErrorContext(ctx, "message failed for the last time", "error", err)
		settle(ctx, log, d.Reject(false))
	default:
		outcome = outcomeRetry
		log.WarnContext(ctx, "message failed", "error", err)
		c.retry(ctx, log, d, max(attempt, 0))
	}
}

func (c *Client) decode(handlers map[string]Handler, d amqp.Delivery) (Handler, uuid.UUID, proto.Message, error) {
	id, err := uuid.Parse(d.MessageId)
	if err != nil || id.Version() != 7 {
		return nil, id, nil, errors.New("message id is not a UUIDv7")
	}
	handle, ok := handlers[d.Type]
	if !ok {
		return nil, id, nil, errors.New("unknown type")
	}
	_, input, err := c.lookup(d.Type)
	if err != nil {
		return nil, id, nil, err
	}
	kind, err := protoregistry.GlobalTypes.FindMessageByName(input.FullName())
	if err != nil {
		return nil, id, nil, err
	}
	body := kind.New().Interface()
	if err := proto.Unmarshal(d.Body, body); err != nil {
		return nil, id, nil, errors.New("body cannot be decoded")
	}
	return handle, id, body, nil
}

// run bounds the handler and turns a panic into a failure.
func run(ctx context.Context, handle Handler, id uuid.UUID, body proto.Message) (err error) {
	ctx, cancel := context.WithTimeout(ctx, handlerTimeout)
	defer cancel()
	defer func() {
		if cause := recover(); cause != nil {
			err = fmt.Errorf("handler panicked: %v", cause)
		}
	}()
	return handle(ctx, id, body)
}

func settle(ctx context.Context, log *slog.Logger, err error) {
	if err != nil {
		log.WarnContext(ctx, "message not settled, so it will be delivered again", "error", err)
	}
}
