//go:build integration

package messaging

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

func TestConsumerAndPublisherRecoverFromAnIdleCut(t *testing.T) {
	f := newFixture(t)
	p := newProxy(t)
	c := f.client(p.url)
	got := make(chan handled, 4)
	f.consume(c, record(got))
	f.send(c, "before", uuid.Nil)
	receive(t, got)
	p.cut()
	f.send(c, "after", uuid.Nil)
	// The message from before the cut may come again first.
	h := receive(t, got)
	for h.user != "after" {
		h = receive(t, got)
	}
}

func TestCutWhilePublishingIsAnErrorTheCallerCanRetry(t *testing.T) {
	f := newFixture(t)
	p := newProxy(t)
	c := f.client(p.url)
	f.send(c, "warm", uuid.Nil)
	f.take("")
	p.hold()
	id := uuid.Must(uuid.NewV7())
	result := make(chan error, 1)
	go func() { result <- c.AsyncRequest(context.Background(), f.key, body("u1"), id) }()
	time.Sleep(200 * time.Millisecond)
	p.cut()
	p.release()
	if err := receive(t, result); !errors.Is(err, ErrUnconfirmed) {
		t.Fatalf("got %v, want ErrUnconfirmed", err)
	}
	f.send(c, "u1", id)
	if got := f.take(""); got.MessageId != id.String() {
		t.Errorf("message id %q", got.MessageId)
	}
}

func TestUnconfirmedPublishFailsInTime(t *testing.T) {
	f := newFixture(t)
	p := newProxy(t)
	c := f.client(p.url)
	f.send(c, "warm", uuid.Nil)
	p.hold()
	defer p.release()
	start := time.Now()
	err := c.AsyncRequest(t.Context(), f.key, body("u1"), uuid.Nil)
	if took := time.Since(start); !errors.Is(err, ErrUnconfirmed) || took < 2*time.Second || took > 6*time.Second {
		t.Errorf("err %v after %v, want ErrUnconfirmed after about 3s", err, took)
	}
}

func TestCutWhileHandlingDeliversAgain(t *testing.T) {
	f := newFixture(t)
	p := newProxy(t)
	c := f.client(p.url)
	started, release := make(chan uuid.UUID, 4), make(chan struct{})
	f.consume(c, func(_ context.Context, id uuid.UUID, _ *authv1.ContactCreatedRequest) error {
		started <- id
		<-release
		return nil
	})
	id := uuid.Must(uuid.NewV7())
	f.send(c, "u1", id)
	receive(t, started)
	p.cut()
	close(release)
	if again := receive(t, started); again != id {
		t.Errorf("redelivered %v, want %v", again, id)
	}
}
