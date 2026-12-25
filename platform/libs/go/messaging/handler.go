package messaging

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

// Handler processes one command. It must have the same effect when it gets a message again. An
// error sends the message to be delivered again later.
type Handler func(ctx context.Context, messageID uuid.UUID, body proto.Message) error

// Typed adapts a function that takes the command's own message type.
func Typed[T proto.Message](fn func(context.Context, uuid.UUID, T) error) Handler {
	return func(ctx context.Context, messageID uuid.UUID, body proto.Message) error {
		typed, ok := body.(T)
		if !ok {
			return fmt.Errorf("messaging: handler does not take %T", body)
		}
		return fn(ctx, messageID, typed)
	}
}
