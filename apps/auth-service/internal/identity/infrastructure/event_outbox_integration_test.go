//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
	identityv1 "distributed-systems/platform/libs/go/gen/identity/v1"
)

type storedEvent struct {
	ID      uuid.UUID
	Topic   string
	Key     string
	Payload []byte
	Headers string
}

func eventsFor(t *testing.T, db *postgres.DB, userID uuid.UUID) (rows []storedEvent) {
	t.Helper()
	err := db.From(t.Context()).Raw("SELECT id, topic, key, payload, headers FROM event_outbox WHERE key = ?",
		userID.String()).Scan(&rows).Error
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestActivationStoresOneEventWithIt(t *testing.T) {
	db, signup := setup(t)
	id := signUp(t, signup, input())
	ctx := trace.ContextWithSpanContext(t.Context(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{7}, SpanID: trace.SpanID{7},
	}))
	complete, reply := completion(db, noListings{}), newMessageID(t)
	// The reply, the same one again, and another for a saga that has ended.
	for _, message := range []uuid.UUID{reply, reply, newMessageID(t)} {
		if err := complete.Execute(ctx, message, id.String()); err != nil {
			t.Fatal(err)
		}
	}
	rows := eventsFor(t, db, id)
	if userStatus(t, db, id) != domain.StatusActive || len(rows) != 1 {
		t.Fatalf("%s with %d events", userStatus(t, db, id), len(rows))
	}
	body := &identityv1.UserRegistered{}
	if err := proto.Unmarshal(rows[0].Payload, body); err != nil || body.GetUserId() != id.String() {
		t.Errorf("payload %v, %v", body, err)
	}
	want := `{"traceparent": "00-07000000000000000000000000000000-0700000000000000-00"}`
	if rows[0].Topic != "identity.user.registered.v1" || rows[0].ID.Version() != 7 || rows[0].Headers != want {
		t.Errorf("topic %q, id %s, headers %s", rows[0].Topic, rows[0].ID, rows[0].Headers)
	}
}

type failingAfterStoring struct{ infrastructure.EventOutbox }

func (f failingAfterStoring) UserRegistered(ctx context.Context, userID uuid.UUID) error {
	if err := f.EventOutbox.UserRegistered(ctx, userID); err != nil {
		return err
	}
	return errors.New("crash before the commit")
}

func TestActivationAndEventAreAtomic(t *testing.T) {
	db, signup := setup(t)
	id := signUp(t, signup, input())
	complete, reply := completion(db, noListings{}), newMessageID(t)
	complete.Events = failingAfterStoring{infrastructure.EventOutbox{DB: db}}
	if err := complete.Execute(t.Context(), reply, id.String()); err == nil {
		t.Fatal("the failure was lost")
	}
	if userStatus(t, db, id) != domain.StatusPending || len(eventsFor(t, db, id)) != 0 {
		t.Fatalf("%s with %d events", userStatus(t, db, id), len(eventsFor(t, db, id)))
	}
	// The reply comes again and takes full effect.
	if err := completion(db, noListings{}).Execute(t.Context(), reply, id.String()); err != nil {
		t.Fatal(err)
	}
	if userStatus(t, db, id) != domain.StatusActive || len(eventsFor(t, db, id)) != 1 {
		t.Errorf("%s with %d events", userStatus(t, db, id), len(eventsFor(t, db, id)))
	}
}

func TestOnlyTheReplyThatWinsStoresAnEvent(t *testing.T) {
	db, signup := setup(t)
	rejected := signUp(t, signup, input())
	for _, message := range []uuid.UUID{newMessageID(t), newMessageID(t)} {
		if err := rejection(db).Execute(t.Context(), message, rejected.String()); err != nil {
			t.Fatal(err)
		}
	}
	if err := completion(db, noListings{}).Execute(t.Context(), newMessageID(t), rejected.String()); err != nil {
		t.Fatal(err)
	}
	if n := len(eventsFor(t, db, rejected)); n != 0 {
		t.Errorf("a rejected user has %d events", n)
	}
	for range 10 {
		id := signUp(t, signup, input())
		var wg sync.WaitGroup
		for _, execute := range []func(context.Context, uuid.UUID, string) error{
			completion(db, noListings{}).Execute, completion(db, noListings{}).Execute, rejection(db).Execute,
		} {
			message := newMessageID(t)
			wg.Go(func() {
				if err := execute(context.Background(), message, id.String()); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		want := 0
		if userStatus(t, db, id) == domain.StatusActive {
			want = 1
		}
		if n := len(eventsFor(t, db, id)); n != want {
			t.Errorf("%s with %d events", userStatus(t, db, id), n)
		}
	}
}
