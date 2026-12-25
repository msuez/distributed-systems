//go:build integration

package infrastructure_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
)

func TestRecoveryIsQueuedOnceForAnActiveUser(t *testing.T) {
	db, signup := setup(t)
	user := newAccount(t, db, signup, "active")
	request, key := requestRecovery(db), uuid.NewString()
	// The address is matched in its normalized form.
	for i, wantReplay := range []bool{false, true} {
		replayed, err := request.Execute(t.Context(), key, "  "+strings.ToUpper(user.email)+" ")
		if err != nil || replayed != wantReplay {
			t.Fatalf("call %d: replayed=%v err=%v", i, replayed, err)
		}
	}
	if n := pendingRequests(t, db, user.id); n != "1" {
		t.Errorf("queued %s requests, want 1", n)
	}
}

func TestRecoveryAnswersTheSameAndQueuesNothingForOthers(t *testing.T) {
	db, signup := setup(t)
	pending := newAccount(t, db, signup, "pending")
	before := scalar(t, db, "SELECT count(*) FROM recovery_requests")
	for _, email := range []string{pending.email, uuid.NewString() + "@example.com"} {
		key := uuid.NewString()
		replayed, err := requestRecovery(db).Execute(t.Context(), key, email)
		if err != nil || replayed {
			t.Fatalf("replayed=%v err=%v", replayed, err)
		}
		// The key is recorded as for a user that exists.
		if n := scalar(t, db, "SELECT count(*) FROM idempotency_keys WHERE key = ?", key); n != "1" {
			t.Errorf("stored %s keys, want 1", n)
		}
	}
	if after := scalar(t, db, "SELECT count(*) FROM recovery_requests"); after != before {
		t.Errorf("requests went from %s to %s", before, after)
	}
}

func TestRecoveryRejectsAMalformedEmailAndAReusedKey(t *testing.T) {
	db, _ := setup(t)
	request, key := requestRecovery(db), uuid.NewString()
	var invalid domain.ValidationError
	if _, err := request.Execute(t.Context(), key, "not-an-email"); !errors.As(err, &invalid) {
		t.Fatalf("got %v, want a validation error", err)
	}
	if _, err := request.Execute(t.Context(), key, "a@example.com"); err != nil {
		t.Fatal(err)
	}
	_, err := request.Execute(t.Context(), key, "b@example.com")
	if !errors.Is(err, application.ErrKeyReused) {
		t.Errorf("got %v, want ErrKeyReused", err)
	}
}
