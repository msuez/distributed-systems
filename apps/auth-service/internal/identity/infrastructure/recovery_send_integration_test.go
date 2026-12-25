//go:build integration

package infrastructure_test

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"testing"
	"time"

	"distributed-systems/platform/libs/go/messaging"
)

const tokenRows = //nolint:gosec // SQL, not a credential
"SELECT count(*) FROM recovery_tokens WHERE user_id = ?"

func TestWorkerSendsATokenAndKeepsOnlyItsHash(t *testing.T) {
	db, signup := setup(t)
	user, broker := queueFor(t, db, signup), &recorder{}
	deliver(t, db, broker)
	if len(broker.sent) != 1 {
		t.Fatalf("sent %d commands, want 1", len(broker.sent))
	}
	got := broker.sent[0]
	command := command0(t, got)
	if got.key != "notification:send-recovery" || got.id.Version() != 7 || command.GetUserId() != user.id.String() {
		t.Errorf("sent %q with id version %d", got.key, got.id.Version())
	}
	hash := sha256.Sum256([]byte(command.GetRescueToken()))
	if n := scalar(t, db, tokenRows+" AND token_hash = ? AND used_at IS NULL", user.id, hash[:]); n != "1" {
		t.Errorf("%s open tokens with the hash of the one sent, want 1", n)
	}
	if left := time.Until(command.GetExpiresAt().AsTime()); left < 14*time.Minute || left > 15*time.Minute+time.Second {
		t.Errorf("expires in %v", left)
	}
	stored := scalar(t, db, "SELECT extract(epoch FROM expires_at - created_at)::int FROM recovery_tokens WHERE user_id = ?", user.id)
	if stored != "900" || pendingRequests(t, db, user.id) != "0" {
		t.Errorf("lifetime %s s, %s requests left", stored, pendingRequests(t, db, user.id))
	}
	if found, err := sendRecovery(db, broker).Execute(t.Context()); found || err != nil {
		t.Errorf("empty queue: found=%v err=%v", found, err)
	}
}

// Otherwise whoever knows an email could end its owner's links by asking again and again.
func TestANewerLinkLeavesTheOlderWorking(t *testing.T) {
	db, signup := setup(t)
	user, _ := sendLink(t, db, signup)
	exec(t, db, "UPDATE recovery_tokens SET created_at = created_at - interval '301 seconds' WHERE user_id = ?", user.id)
	ask(t, db, user)
	deliver(t, db, &recorder{})
	open := scalar(t, db, tokenRows+" AND used_at IS NULL", user.id)
	if all := scalar(t, db, tokenRows, user.id); all != "2" || open != "2" {
		t.Errorf("%s tokens, %s open, want 2 and 2", all, open)
	}
}

func TestWorkerDropsRequestsThatMustNotBeAnswered(t *testing.T) {
	db, signup := setup(t)
	for name, spoil := range map[string]func(account){
		"too old": func(u account) {
			exec(t, db, "UPDATE recovery_requests SET created_at = now() - interval '16 minutes' WHERE user_id = ?", u.id)
		},
		"user not active": func(u account) { exec(t, db, "UPDATE users SET status = 'pending' WHERE id = ?", u.id) },
		"sent a link lately": func(u account) {
			deliver(t, db, &recorder{})
			exec(t, db, "UPDATE recovery_tokens SET created_at = now() - interval '290 seconds' WHERE user_id = ?", u.id)
			ask(t, db, u)
		},
	} {
		t.Run(name, func(t *testing.T) {
			user := queueFor(t, db, signup)
			spoil(user)
			before, broker := scalar(t, db, tokenRows, user.id), &recorder{}
			deliver(t, db, broker)
			if len(broker.sent) != 0 || scalar(t, db, tokenRows, user.id) != before || pendingRequests(t, db, user.id) != "0" {
				t.Errorf("sent %d commands, %s requests left", len(broker.sent), pendingRequests(t, db, user.id))
			}
		})
	}
}

func TestAFailedPublishKeepsTheRequestAndTheOldToken(t *testing.T) {
	db, signup := setup(t)
	user, _ := sendLink(t, db, signup)
	exec(t, db, "UPDATE recovery_tokens SET created_at = created_at - interval '6 minutes' WHERE user_id = ?", user.id)
	ask(t, db, user)
	away := errors.New("broker is away")
	broker := &recorder{after: func() error { return away }}
	if _, err := sendRecovery(db, broker).Execute(t.Context()); !errors.Is(err, away) {
		t.Fatalf("got %v", err)
	}
	open := scalar(t, db, tokenRows+" AND used_at IS NULL", user.id)
	if all := scalar(t, db, tokenRows, user.id); all != "1" || open != "1" || pendingRequests(t, db, user.id) != "1" {
		t.Fatalf("%s tokens, %s open, %s requests", all, open, pendingRequests(t, db, user.id))
	}
	broker.after = nil
	deliver(t, db, broker)
	if first, next := command0(t, broker.sent[0]), command0(t, broker.sent[1]); first.GetRescueToken() == next.GetRescueToken() {
		t.Error("the next try sent the same token")
	}
}

// The broker may have the command, and every other try would email one more link.
func TestAnUnconfirmedLinkCountsAsSent(t *testing.T) {
	db, signup := setup(t)
	user := queueFor(t, db, signup)
	broker := &recorder{after: func() error { return fmt.Errorf("publish: %w", messaging.ErrUnconfirmed) }}
	deliver(t, db, broker)
	if tokens := scalar(t, db, tokenRows, user.id); tokens != "1" || pendingRequests(t, db, user.id) != "0" {
		t.Errorf("%s tokens, %s requests left, want 1 and 0", tokens, pendingRequests(t, db, user.id))
	}
}
