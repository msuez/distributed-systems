//go:build integration

package messaging

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/protobuf/reflect/protoreflect"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

// fixture is one test's own service, so that tests never share queues.
type fixture struct {
	t       *testing.T
	service string
	key     string
	conn    *amqp.Connection
	broker  *amqp.Channel
}

func brokerURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("AMQP_URL")
	if url == "" {
		t.Fatal("AMQP_URL is required")
	}
	return url
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	conn, err := amqp.Dial(brokerURL(t))
	if err != nil {
		t.Fatal("cannot reach RabbitMQ:", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	service := "test-" + strings.ToLower(uuid.NewString())
	f := &fixture{t: t, service: service, key: service + ":ping", conn: conn, broker: ch}
	t.Cleanup(func() {
		cleanup, err := conn.Channel()
		if err == nil {
			for _, suffix := range []string{"", ".retry.1s", ".retry.5s", ".retry.30s", ".dead"} {
				_, _ = cleanup.QueueDelete(service+".commands"+suffix, false, false, false)
			}
		}
		_ = conn.Close()
	})
	return f
}

// client returns a client of this service at url, with short delays.
func (f *fixture) client(url string) *Client {
	f.t.Helper()
	c, err := Connect(url, f.service)
	if err != nil {
		f.t.Fatal(err)
	}
	c.delays = [3]time.Duration{50 * time.Millisecond, 60 * time.Millisecond, 70 * time.Millisecond}
	c.lookup = func(key string) (string, protoreflect.MessageDescriptor, error) {
		if key != f.key {
			return "", nil, fmt.Errorf("unknown command %q", key)
		}
		return f.service, (&authv1.ContactCreatedRequest{}).ProtoReflect().Descriptor(), nil
	}
	f.t.Cleanup(c.Close)
	return c
}

// consume runs a consumer until the returned stop is called, which waits for it.
func (f *fixture) consume(c *Client, handle func(context.Context, uuid.UUID, *authv1.ContactCreatedRequest) error) (stop func()) {
	f.t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- c.Consume(ctx, map[string]Handler{f.key: Typed(handle)}) }()
	stop = func() {
		cancel()
		select {
		case err := <-done:
			done <- err
			if err != nil {
				f.t.Error(err)
			}
		case <-time.After(20 * time.Second):
			f.t.Error("consumer did not stop")
		}
	}
	f.t.Cleanup(stop)
	return stop
}

func body(user string) *authv1.ContactCreatedRequest {
	return &authv1.ContactCreatedRequest{UserId: user}
}

// send publishes until the broker confirms, as a caller that retries would.
func (f *fixture) send(c *Client, user string, id uuid.UUID) {
	f.t.Helper()
	eventually(f.t, func() error { return c.AsyncRequest(context.Background(), f.key, body(user), id) })
}
