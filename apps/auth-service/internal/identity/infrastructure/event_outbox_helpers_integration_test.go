//go:build integration

package infrastructure_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !done(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("still waiting for", what)
		}
	}
}

// emptyEventOutbox removes what earlier tests left, and then writes n events.
func emptyEventOutbox(t *testing.T, db *postgres.DB, n int) (ids []uuid.UUID) {
	t.Helper()
	if err := db.From(t.Context()).Exec("DELETE FROM event_outbox").Error; err != nil {
		t.Fatal(err)
	}
	for range n {
		if err := (infrastructure.EventOutbox{DB: db}).UserRegistered(t.Context(), uuid.New()); err != nil {
			t.Fatal(err)
		}
	}
	err := db.From(t.Context()).Raw("SELECT id FROM event_outbox ORDER BY id").Scan(&ids).Error
	if err != nil || len(ids) != n {
		t.Fatalf("event outbox holds %d of %d, %v", len(ids), n, err)
	}
	return ids
}

func eventsLeft(t *testing.T, db *postgres.DB) string {
	t.Helper()
	return scalar(t, db, "SELECT count(*) FROM event_outbox")
}
