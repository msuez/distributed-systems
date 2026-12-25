package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/protobuf/proto"
)

// message is what an outbox row holds besides its address. The id is the message id, fixed here so
// that publishing it again is recognised, and the trace of ctx is kept for whoever publishes it.
type message struct {
	id      uuid.UUID
	payload []byte
	headers string
}

func newMessage(ctx context.Context, body proto.Message) (message, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return message{}, err
	}
	payload, err := proto.Marshal(body)
	if err != nil {
		return message{}, fmt.Errorf("encode %s: %w", body.ProtoReflect().Descriptor().FullName(), err)
	}
	trace := propagation.MapCarrier{}
	propagation.TraceContext{}.Inject(ctx, trace)
	headers, err := json.Marshal(trace)
	if err != nil {
		return message{}, err
	}
	return message{id: id, payload: payload, headers: string(headers)}, nil
}
