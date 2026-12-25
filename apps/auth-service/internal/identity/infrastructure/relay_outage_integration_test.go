//go:build integration

package infrastructure_test

import (
	"context"
	"io"
	"net"
	"net/url"
	"os"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"

	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/platform/libs/go/messaging"
)

// gatedBroker is the real broker behind a proxy that refuses connections until opened.
func gatedBroker(t *testing.T) (address string, open func()) {
	t.Helper()
	target, err := url.Parse(os.Getenv("AMQP_URL"))
	if err != nil {
		t.Fatal("AMQP_URL is not a URL")
	}
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	var up atomic.Bool
	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}
			server, err := (&net.Dialer{}).DialContext(context.Background(), "tcp", target.Host)
			if err != nil || !up.Load() {
				_ = client.Close()
				continue
			}
			go func() { _, _ = io.Copy(server, client); _ = server.Close() }()
			go func() { _, _ = io.Copy(client, server); _ = client.Close() }()
		}
	}()
	proxied := *target
	proxied.Host = listener.Addr().String()
	return proxied.String(), func() { up.Store(true) }
}

// received takes the wanted messages off a queue and puts every other one back.
func received(t *testing.T, queue string, wanted []uuid.UUID) (got []uuid.UUID) {
	t.Helper()
	conn, err := amqp.Dial(os.Getenv("AMQP_URL"))
	if err != nil {
		t.Fatal("cannot reach RabbitMQ:", err)
	}
	// Closing returns the unacknowledged messages to the queue.
	defer func() { _ = conn.Close() }()
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); len(got) < len(wanted) && time.Now().Before(deadline); {
		delivery, ok, err := ch.Get(queue, false)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		if id, err := uuid.Parse(delivery.MessageId); err == nil && slices.Contains(wanted, id) {
			got = append(got, id)
			if err := delivery.Ack(false); err != nil {
				t.Fatal(err)
			}
		}
	}
	return got
}

func TestRelayCatchesUpWhenTheBrokerComesBack(t *testing.T) {
	db, _ := setup(t)
	want := emptyOutbox(t, db, 3)
	address, open := gatedBroker(t)
	client, err := messaging.Connect(address, "auth")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- infrastructure.Relay{DB: db, Requester: client}.Run(ctx) }()
	time.Sleep(time.Second)
	if n := left(t, db); n != "3" {
		t.Errorf("left %s with the broker down", n)
	}
	open()
	for deadline := time.Now().Add(20 * time.Second); left(t, db) != "0" && time.Now().Before(deadline); {
		time.Sleep(50 * time.Millisecond)
	}
	cancel()
	if err := <-stopped; err != nil {
		t.Error(err)
	}
	if got := received(t, "notification.commands", want); !slices.Equal(got, want) {
		t.Errorf("received %v, want %v", got, want)
	}
}
