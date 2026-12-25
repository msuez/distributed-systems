//go:build integration

package messaging

import (
	"fmt"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// take removes one message from a queue of this service, waiting for it.
func (f *fixture) take(suffix string) amqp.Delivery {
	f.t.Helper()
	var got amqp.Delivery
	eventually(f.t, func() error {
		d, ok, err := f.broker.Get(f.service+".commands"+suffix, true)
		if err == nil && !ok {
			err = fmt.Errorf("%s is empty", suffix)
		}
		got = d
		return err
	})
	return got
}

func (f *fixture) count(suffix string) int {
	f.t.Helper()
	q, err := f.broker.QueueDeclarePassive(f.service+".commands"+suffix, true, false, false, false, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	return q.Messages
}

func eventually(t *testing.T, check func() error) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		err := check()
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(15 * time.Second):
		t.Fatal("nothing received")
		panic("unreachable")
	}
}

// awaitConsumer waits until the service consumes, which it does once its queues exist.
func (f *fixture) awaitConsumer() {
	f.t.Helper()
	eventually(f.t, func() error {
		// A passive declaration of a missing queue closes its channel.
		ch, err := f.conn.Channel()
		if err != nil {
			return err
		}
		defer func() { _ = ch.Close() }()
		q, err := ch.QueueDeclarePassive(f.service+".commands", true, false, false, false, nil)
		if err == nil && q.Consumers == 0 {
			err = fmt.Errorf("no consumer yet")
		}
		return err
	})
}
