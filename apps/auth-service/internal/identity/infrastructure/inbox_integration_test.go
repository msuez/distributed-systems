//go:build integration

package infrastructure_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
)

// messageFrom returns the id of a message created age ago.
func messageFrom(t *testing.T, age time.Duration) uuid.UUID {
	t.Helper()
	id := newMessageID(t)
	millis := time.Now().Add(-age).UnixMilli()
	for i := range 6 {
		id[i] = byte(millis >> (40 - 8*i)) //nolint:gosec // keeping one byte is the point
	}
	return id
}

func TestInboxForgetsMessagesAfterAWeek(t *testing.T) {
	db, _ := setup(t)
	inbox := infrastructure.Inbox{DB: db}
	old, recent := messageFrom(t, 8*24*time.Hour), messageFrom(t, 6*24*time.Hour)
	for _, id := range []uuid.UUID{old, recent} {
		if fresh, err := inbox.Record(t.Context(), id); err != nil || !fresh {
			t.Fatalf("fresh %v, %v", fresh, err)
		}
	}
	if err := inbox.RemoveOld(t.Context()); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[uuid.UUID]bool{old: true, recent: false} {
		if fresh, err := inbox.Record(t.Context(), id); err != nil || fresh != want {
			t.Errorf("%v: fresh %v, %v, want %v", id, fresh, err, want)
		}
	}
}
