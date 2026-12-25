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

	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/platform/libs/go/events"
)

// topicLog stands in for Kafka. It takes at most limit events of each call, when limit is set.
type topicLog struct {
	mu    sync.Mutex
	sent  []events.Event
	limit int
	after func()
}

func (l *topicLog) Publish(ctx context.Context, batch ...events.Event) (int, error) {
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	time.Sleep(time.Millisecond)
	l.mu.Lock()
	defer l.mu.Unlock()
	var err error
	if l.limit > 0 && len(batch) > l.limit {
		batch, err = batch[:l.limit], errors.New("no acknowledgement")
	}
	l.sent = append(l.sent, batch...)
	if l.after != nil {
		l.after()
	}
	return len(batch), err
}

func (l *topicLog) ids() (ids []uuid.UUID) {
	for _, e := range l.sent {
		ids = append(ids, e.ID)
	}
	return ids
}

func TestTwoEventRelaysPublishInOrderAndOnce(t *testing.T) {
	db, _ := setup(t)
	want := emptyEventOutbox(t, db, 130)
	log := &topicLog{}
	ctx, cancel := context.WithCancel(t.Context())
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			if err := (infrastructure.EventRelay{DB: db, Publisher: log}).Run(ctx); err != nil {
				t.Error(err)
			}
		})
	}
	waitFor(t, "an empty event outbox", func() bool { return eventsLeft(t, db) == "0" })
	cancel()
	wg.Wait()
	if !slices.Equal(log.ids(), want) {
		t.Fatalf("published %d events, want %d once each and in order", len(log.ids()), len(want))
	}
}

func TestEventCrashBetweenPublishAndDeleteOnlyDuplicates(t *testing.T) {
	db, _ := setup(t)
	want := emptyEventOutbox(t, db, 3)
	ctx, crash := context.WithCancel(t.Context())
	log := &topicLog{after: crash}
	relay := infrastructure.EventRelay{DB: db, Publisher: log}
	if _, err := relay.Drain(ctx); err == nil || eventsLeft(t, db) != "3" {
		t.Fatalf("err %v, left %s", err, eventsLeft(t, db))
	}
	log.after = nil
	if n, err := relay.Drain(t.Context()); err != nil || n != 3 {
		t.Fatalf("drained %d, %v", n, err)
	}
	if !slices.Equal(log.ids(), append(slices.Clone(want), want...)) || eventsLeft(t, db) != "0" {
		t.Errorf("published %v, want %v twice with the same message ids", log.ids(), want)
	}
}

func TestEventRelayKeepsWhatWasNotAcknowledged(t *testing.T) {
	db, _ := setup(t)
	want := emptyEventOutbox(t, db, 3)
	log := &topicLog{limit: 1}
	n, err := (infrastructure.EventRelay{DB: db, Publisher: log}).Drain(t.Context())
	var kept []uuid.UUID
	if err := db.From(t.Context()).Raw("SELECT id FROM event_outbox ORDER BY id").Scan(&kept).Error; err != nil {
		t.Fatal(err)
	}
	if err == nil || n != 1 || !slices.Equal(kept, want[1:]) {
		t.Errorf("drained %d, kept %v of %v, %v", n, kept, want, err)
	}
}

func TestEventRelayKeepsEverythingWhileKafkaIsAway(t *testing.T) {
	db, _ := setup(t)
	emptyEventOutbox(t, db, 3)
	client, err := events.Connect("127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if n, err := (infrastructure.EventRelay{DB: db, Publisher: client}).Drain(t.Context()); err == nil || n != 0 {
		t.Errorf("drained %d, %v", n, err)
	}
	if n := eventsLeft(t, db); n != "3" {
		t.Errorf("left %s", n)
	}
}
