//go:build integration

package messaging

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

type handled struct {
	id    uuid.UUID
	user  string
	trace trace.TraceID
}

func record(into chan<- handled) func(context.Context, uuid.UUID, *authv1.ContactCreatedRequest) error {
	return func(ctx context.Context, id uuid.UUID, req *authv1.ContactCreatedRequest) error {
		into <- handled{id, req.GetUserId(), trace.SpanContextFromContext(ctx).TraceID()}
		return nil
	}
}

func TestHandlerGetsTheMessageAndItsTrace(t *testing.T) {
	f := newFixture(t)
	c := f.client(brokerURL(t))
	got := make(chan handled, 1)
	stop := f.consume(c, record(got))
	sent := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}, TraceFlags: trace.FlagsSampled,
	})
	id := uuid.Must(uuid.NewV7())
	ctx := trace.ContextWithSpanContext(t.Context(), sent)
	eventually(t, func() error { return c.AsyncRequest(ctx, f.key, body("u1"), id) })
	if h := receive(t, got); h.id != id || h.user != "u1" || h.trace != sent.TraceID() {
		t.Errorf("handled %+v", h)
	}
	stop()
	if n := f.count(""); n != 0 {
		t.Errorf("messages left = %d, want 0: success acknowledges", n)
	}
}

func TestFailingHandlerGoesThroughTheDelaysToTheDeadQueue(t *testing.T) {
	f := newFixture(t)
	c := f.client(brokerURL(t))
	c.delays = [3]time.Duration{100 * time.Millisecond, 300 * time.Millisecond, 500 * time.Millisecond}
	var mu sync.Mutex
	var calls []time.Time
	f.consume(c, func(context.Context, uuid.UUID, *authv1.ContactCreatedRequest) error {
		mu.Lock()
		defer mu.Unlock()
		calls = append(calls, time.Now())
		return errors.New("nope")
	})
	id := uuid.Must(uuid.NewV7())
	f.send(c, "u1", id)
	dead := f.take(".dead")
	mu.Lock()
	defer mu.Unlock()
	if len(calls) != 4 {
		t.Fatalf("calls = %d, want 4", len(calls))
	}
	for i, delay := range c.delays {
		if gap := calls[i+1].Sub(calls[i]); gap < delay*8/10 {
			t.Errorf("retry %d after %v, want at least %v less a fifth", i+1, gap, delay)
		}
	}
	if dead.Headers["x-attempt"] != "3" || dead.MessageId != id.String() || dead.Type != f.key {
		t.Errorf("dead message %v %q %q", dead.Headers["x-attempt"], dead.MessageId, dead.Type)
	}
}

func TestRetrySucceeds(t *testing.T) {
	f := newFixture(t)
	c := f.client(brokerURL(t))
	var calls atomic.Int32
	ids := make(chan uuid.UUID, 4)
	stop := f.consume(c, func(_ context.Context, id uuid.UUID, _ *authv1.ContactCreatedRequest) error {
		ids <- id
		if calls.Add(1) == 1 {
			return errors.New("once")
		}
		return nil
	})
	id := uuid.Must(uuid.NewV7())
	f.send(c, "u1", id)
	if first, second := receive(t, ids), receive(t, ids); first != id || second != id {
		t.Errorf("ids %v %v, want %v", first, second, id)
	}
	stop()
	if f.count("") != 0 || f.count(".dead") != 0 {
		t.Error("a message was left behind")
	}
}

func TestPanicIsAFailureLikeAnyOther(t *testing.T) {
	f := newFixture(t)
	c := f.client(brokerURL(t))
	f.consume(c, func(context.Context, uuid.UUID, *authv1.ContactCreatedRequest) error { panic("boom") })
	f.send(c, "u1", uuid.Nil)
	if dead := f.take(".dead"); dead.Headers["x-attempt"] != "3" {
		t.Errorf("x-attempt %v", dead.Headers["x-attempt"])
	}
}
