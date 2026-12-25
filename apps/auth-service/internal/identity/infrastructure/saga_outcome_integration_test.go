//go:build integration

package infrastructure_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
)

func TestContactCreatedActivatesTheUserOnce(t *testing.T) {
	db, signup := setup(t)
	in := input()
	id := signUp(t, signup, in)
	if err := signin(t, db, in); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Errorf("pending user signed in: %v", err)
	}
	listings := &countedListings{}
	complete, message := completion(db, listings), newMessageID(t)
	// The same message again, then another reply about the same user.
	for _, messageID := range []uuid.UUID{message, message, newMessageID(t)} {
		if err := complete.Execute(t.Context(), messageID, id.String()); err != nil {
			t.Fatal(err)
		}
	}
	assertCompleted(t, db, id)
	if err := signin(t, db, in); err != nil {
		t.Errorf("active user cannot sign in: %v", err)
	}
	// A duplicate expires too: the first attempt may have died right after its commit.
	if listings.expired != 3 {
		t.Errorf("expiries = %d, want 3", listings.expired)
	}
}

func TestContactRejectedCompensatesOnceAndFreesTheEmail(t *testing.T) {
	db, signup := setup(t)
	in := input()
	reject := rejection(db)
	seen := map[uuid.UUID]bool{}
	// Several rounds: rejected rows all hold the same empty email.
	for range 3 {
		id := signUp(t, signup, in)
		if seen[id] || userStatus(t, db, id) != domain.StatusPending {
			t.Fatal("the released email cannot sign up again")
		}
		seen[id] = true
		message := newMessageID(t)
		for _, messageID := range []uuid.UUID{message, message, newMessageID(t)} {
			if err := reject.Execute(t.Context(), messageID, id.String()); err != nil {
				t.Fatal(err)
			}
		}
		assertCompensated(t, db, id)
		if err := signin(t, db, in); !errors.Is(err, domain.ErrUnauthenticated) {
			t.Errorf("rejected user signed in: %v", err)
		}
	}
}

func TestOverdueSagaIsCompensated(t *testing.T) {
	db, signup := setup(t)
	signup.Deadline = 0
	id := signUp(t, signup, input())
	for range 2 {
		if err := expiry(db).Execute(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	assertCompensated(t, db, id)
}

func TestNothingPersonalStaysInTheOutboxOnceTheDeleteIsPublished(t *testing.T) {
	db, signup := setup(t)
	for _, deadline := range []bool{false, true} {
		emptyOutbox(t, db, 0)
		if deadline {
			signup.Deadline = 0
		}
		in := input()
		in.Name = "Nobody " + uuid.NewString()
		id := signUp(t, signup, in)
		var err error
		if deadline {
			err = expiry(db).Execute(t.Context())
		} else {
			err = rejection(db).Execute(t.Context(), newMessageID(t), id.String())
		}
		if err != nil {
			t.Fatal(err)
		}
		broker := &recorder{}
		if _, err := (infrastructure.Relay{DB: db, Requester: broker}).Drain(t.Context()); err != nil {
			t.Fatal(err)
		}
		held := scalar(t, db, `SELECT count(*) FROM outbox WHERE position(convert_to(?, 'UTF8') IN payload) > 0
			OR position(convert_to(?, 'UTF8') IN payload) > 0`, in.Email, in.Name)
		if len(broker.sent) == 0 || broker.sent[len(broker.sent)-1].key != deleteContact || held != "0" {
			t.Errorf("deadline %v: published %d, rows with personal data %s", deadline, len(broker.sent), held)
		}
	}
}
