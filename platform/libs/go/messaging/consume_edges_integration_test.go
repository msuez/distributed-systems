//go:build integration

package messaging

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/protobuf/proto"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

func TestUnprocessableMessagesGoStraightToTheDeadQueue(t *testing.T) {
	f := newFixture(t)
	c := f.client(brokerURL(t))
	var calls atomic.Int32
	f.consume(c, func(context.Context, uuid.UUID, *authv1.ContactCreatedRequest) error {
		calls.Add(1)
		return nil
	})
	good, err := proto.Marshal(body("u1"))
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.Must(uuid.NewV7()).String()
	f.awaitConsumer()
	for name, m := range map[string]amqp.Publishing{
		"no id":            {Type: f.key, Body: good},
		"invalid id":       {Type: f.key, Body: good, MessageId: "1"},
		"id not version 7": {Type: f.key, Body: good, MessageId: uuid.NewString()},
		"unknown type":     {Type: "other:thing", Body: good, MessageId: id},
		"undecodable":      {Type: f.key, Body: []byte{0xff, 0xff}, MessageId: id},
	} {
		if err := f.broker.PublishWithContext(t.Context(), "", f.service+".commands", true, false, m); err != nil {
			t.Fatal(err)
		}
		if dead := f.take(".dead"); dead.MessageId != m.MessageId || dead.Type != m.Type {
			t.Errorf("%s: dead %q %q", name, dead.MessageId, dead.Type)
		}
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("handler calls = %d, want 0", n)
	}
}

func TestShutdownFinishesRunningHandlersAndLeavesTheRest(t *testing.T) {
	f := newFixture(t)
	c := f.client(brokerURL(t))
	started, release := make(chan struct{}, 20), make(chan struct{})
	var finished atomic.Int32
	stop := f.consume(c, func(ctx context.Context, _ uuid.UUID, _ *authv1.ContactCreatedRequest) error {
		started <- struct{}{}
		<-release
		if ctx.Err() == nil {
			finished.Add(1)
		}
		return ctx.Err()
	})
	for range 15 {
		f.send(c, "u", uuid.Nil)
	}
	for range maxHandlers {
		receive(t, started)
	}
	select {
	case <-started:
		t.Fatal("more than 10 handlers at once")
	case <-time.After(200 * time.Millisecond):
	}
	stopped := make(chan struct{})
	go func() { stop(); close(stopped) }()
	select {
	case <-stopped:
		t.Fatal("stopped while handlers were running")
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	receive(t, stopped)
	eventually(t, func() error {
		if n := f.count(""); n != 5 || finished.Load() != maxHandlers {
			return errors.New("want 10 finished and 5 left")
		}
		return nil
	})
}
