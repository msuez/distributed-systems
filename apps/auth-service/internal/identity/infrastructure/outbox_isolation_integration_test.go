//go:build integration

package infrastructure_test

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/platform/libs/go/events"
)

// stuck never answers, like a broker that accepts connections and nothing more.
type stuck struct{}

func (stuck) Publish(ctx context.Context, _ ...events.Event) (int, error) {
	<-ctx.Done()
	return 0, ctx.Err()
}

func (stuck) AsyncRequest(ctx context.Context, _ string, _ proto.Message, _ uuid.UUID) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestCommandsAndEventsDoNotWaitForEachOther(t *testing.T) {
	db, _ := setup(t)
	for name, c := range map[string]struct {
		publisher infrastructure.Publisher
		requester infrastructure.Requester
		left      func() string
	}{
		"Kafka stuck":    {stuck{}, &recorder{}, func() string { return left(t, db) }},
		"RabbitMQ stuck": {&topicLog{}, stuck{}, func() string { return eventsLeft(t, db) }},
	} {
		t.Run(name, func(t *testing.T) {
			emptyOutbox(t, db, 3)
			emptyEventOutbox(t, db, 3)
			ctx, cancel := context.WithCancel(t.Context())
			var wg sync.WaitGroup
			t.Cleanup(func() { cancel(); wg.Wait() })
			wg.Go(func() { _ = infrastructure.EventRelay{DB: db, Publisher: c.publisher}.Run(ctx) })
			wg.Go(func() { _ = infrastructure.Relay{DB: db, Requester: c.requester}.Run(ctx) })
			waitFor(t, "the other outbox", func() bool { return c.left() == "0" })
		})
	}
}
