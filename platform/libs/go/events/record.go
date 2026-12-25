package events

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/protobuf/proto"
)

// Event is one fact to publish.
type Event struct {
	Topic string
	// Key is the id of the entity the fact is about. Order is kept among events that share it.
	Key string
	// ID is the message id, a UUIDv7. Publishing an event again with it lets consumers tell.
	ID uuid.UUID
	// Body is of the type the topic carries.
	Body proto.Message
	// Traceparent of whoever caused the event, when there is one.
	Traceparent string
}

// record checks event against the contract and encodes it.
func (c *Client) record(event Event) (*kgo.Record, error) {
	kind, err := c.lookup(event.Topic)
	if err != nil {
		return nil, err
	}
	want := kind.Descriptor().FullName()
	if event.Body == nil || event.Body.ProtoReflect().Descriptor().FullName() != want {
		return nil, fmt.Errorf("%s takes %s", event.Topic, want)
	}
	if event.Key == "" {
		return nil, errors.New("an event needs a key")
	}
	if event.ID.Version() != 7 {
		return nil, fmt.Errorf("message id %s is not a UUIDv7", event.ID)
	}
	value, err := proto.Marshal(event.Body)
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", want, err)
	}
	record := &kgo.Record{
		Topic: event.Topic, Key: []byte(event.Key), Value: value,
		Headers: []kgo.RecordHeader{{Key: "message-id", Value: []byte(event.ID.String())}},
	}
	if event.Traceparent != "" {
		record.Headers = append(record.Headers, kgo.RecordHeader{Key: "traceparent", Value: []byte(event.Traceparent)})
	}
	return record, nil
}
