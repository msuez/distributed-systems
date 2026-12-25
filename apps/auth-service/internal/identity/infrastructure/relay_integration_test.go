//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

type sent struct {
	key   string
	id    uuid.UUID
	body  []byte
	trace trace.TraceID
}

// recorder stands in for the broker.
type recorder struct {
	mu    sync.Mutex
	sent  []sent
	after func() error
}

func (r *recorder) AsyncRequest(ctx context.Context, key string, body proto.Message, id uuid.UUID) error {
	// The real client cannot publish for a caller that is gone.
	if ctx.Err() != nil {
		return ctx.Err()
	}
	encoded, err := proto.Marshal(body)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sent = append(r.sent, sent{key, id, encoded, trace.SpanContextFromContext(ctx).TraceID()})
	if r.after != nil {
		return r.after()
	}
	return nil
}

func (r *recorder) ids() (ids []uuid.UUID) {
	for _, m := range r.sent {
		ids = append(ids, m.id)
	}
	return ids
}

// emptyOutbox removes what earlier tests left, and then writes n commands.
func emptyOutbox(t *testing.T, db *postgres.DB, n int) (ids []uuid.UUID) {
	t.Helper()
	if err := db.From(t.Context()).Exec("DELETE FROM outbox").Error; err != nil {
		t.Fatal(err)
	}
	ctx := trace.ContextWithSpanContext(t.Context(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{7}, SpanID: trace.SpanID{7},
	}))
	for range n {
		if err := (infrastructure.Outbox{DB: db}).DeleteContact(ctx, uuid.New()); err != nil {
			t.Fatal(err)
		}
	}
	err := db.From(t.Context()).Raw("SELECT id FROM outbox ORDER BY id").Scan(&ids).Error
	if err != nil || len(ids) != n {
		t.Fatalf("outbox holds %d of %d, %v", len(ids), n, err)
	}
	return ids
}

func left(t *testing.T, db *postgres.DB) string {
	t.Helper()
	return scalar(t, db, "SELECT count(*) FROM outbox")
}

func TestTwoRelaysPublishInOrderAndOnce(t *testing.T) {
	db, _ := setup(t)
	want := emptyOutbox(t, db, 130)
	broker := &recorder{after: func() error { time.Sleep(time.Millisecond); return nil }}
	ctx, cancel := context.WithCancel(t.Context())
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			if err := (infrastructure.Relay{DB: db, Requester: broker}).Run(ctx); err != nil {
				t.Error(err)
			}
		})
	}
	for deadline := time.Now().Add(10 * time.Second); left(t, db) != "0" && time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	wg.Wait()
	if !slices.Equal(broker.ids(), want) {
		t.Fatalf("published %d messages, want %d once each and in order", len(broker.ids()), len(want))
	}
	first := broker.sent[0]
	if first.key != deleteContact || first.trace != (trace.TraceID{7}) || len(first.body) == 0 {
		t.Errorf("published %q with trace %v", first.key, first.trace)
	}
}

func TestCrashBetweenPublishAndDeleteOnlyDuplicates(t *testing.T) {
	db, _ := setup(t)
	want := emptyOutbox(t, db, 3)
	ctx, crash := context.WithCancel(t.Context())
	broker := &recorder{after: func() error { crash(); return nil }}
	relay := infrastructure.Relay{DB: db, Requester: broker}
	if _, err := relay.Drain(ctx); err == nil || left(t, db) != "3" {
		t.Fatalf("err %v, left %s", err, left(t, db))
	}
	broker.after = nil
	if n, err := relay.Drain(t.Context()); err != nil || n != 3 {
		t.Fatalf("drained %d, %v", n, err)
	}
	if !slices.Equal(broker.ids(), append([]uuid.UUID{want[0]}, want...)) || left(t, db) != "0" {
		t.Errorf("published %v, want %v with the first one twice", broker.ids(), want)
	}
}

func TestRelayKeepsWhatTheBrokerDidNotConfirm(t *testing.T) {
	db, _ := setup(t)
	want := emptyOutbox(t, db, 3)
	calls := 0
	broker := &recorder{after: func() error {
		if calls++; calls > 1 {
			return errors.New("no confirmation")
		}
		return nil
	}}
	n, err := (infrastructure.Relay{DB: db, Requester: broker}).Drain(t.Context())
	if err == nil || n != 1 || left(t, db) != "2" || broker.ids()[0] != want[0] {
		t.Errorf("drained %d, left %s, %v", n, left(t, db), err)
	}
}
