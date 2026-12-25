//go:build integration

package infrastructure_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
)

func TestTwoWorkersSendEachLinkOnce(t *testing.T) {
	db, signup := setup(t)
	queueFor(t, db, signup)
	const users = 8
	for range users - 1 {
		ask(t, db, newAccount(t, db, signup, "active"))
	}
	broker := &recorder{after: func() error { time.Sleep(5 * time.Millisecond); return nil }}
	ctx, cancel := context.WithCancel(t.Context())
	var wg sync.WaitGroup
	for range 2 {
		worker := infrastructure.RecoveryWorker{Send: sendRecovery(db, broker).Execute}
		wg.Go(func() {
			if err := worker.Run(ctx); err != nil {
				t.Error(err)
			}
		})
	}
	queued := func() string { return scalar(t, db, "SELECT count(*) FROM recovery_requests") }
	for deadline := time.Now().Add(10 * time.Second); queued() != "0" && time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	wg.Wait()
	seen := map[string]bool{}
	for _, m := range broker.sent {
		seen[command0(t, m).GetUserId()] = true
	}
	if len(broker.sent) != users || len(seen) != users {
		t.Errorf("sent %d links to %d users, want %d", len(broker.sent), len(seen), users)
	}
}

func TestCleanupRemovesOnlyExpiredTokens(t *testing.T) {
	db, signup := setup(t)
	expired, _ := sendLink(t, db, signup)
	live, _ := sendLink(t, db, signup)
	exec(t, db, "UPDATE recovery_tokens SET expires_at = now() - interval '1 second' WHERE user_id = ?", expired.id)
	if err := (infrastructure.RescueTokens{DB: db}).RemoveExpired(t.Context()); err != nil {
		t.Fatal(err)
	}
	if old, kept := scalar(t, db, tokenRows, expired.id), scalar(t, db, tokenRows, live.id); old != "0" || kept != "1" {
		t.Errorf("%s expired and %s live tokens left, want 0 and 1", old, kept)
	}
}
