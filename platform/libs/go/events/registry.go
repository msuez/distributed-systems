package events

import (
	"fmt"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	identityv1 "distributed-systems/platform/libs/go/gen/identity/v1"
)

// UserRegistered is the topic of identityv1.UserRegistered.
const UserRegistered = "identity.user.registered.v1"

// messageType returns the type of the events on topic.
func messageType(topic string) (protoreflect.MessageType, error) {
	switch topic {
	case UserRegistered:
		return (&identityv1.UserRegistered{}).ProtoReflect().Type(), nil
	default:
		return nil, fmt.Errorf("unknown topic %q", topic)
	}
}

// New returns an empty message of the type topic carries.
func New(topic string) (proto.Message, error) {
	kind, err := messageType(topic)
	if err != nil {
		return nil, fmt.Errorf("events: %w", err)
	}
	return kind.New().Interface(), nil
}
