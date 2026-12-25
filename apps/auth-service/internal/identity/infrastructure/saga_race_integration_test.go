//go:build integration

package infrastructure_test

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

func TestLateRepliesChangeNothing(t *testing.T) {
	db, signup := setup(t)
	signup.Deadline = 0
	expired := signUp(t, signup, input())
	if err := expiry(db).Execute(t.Context()); err != nil {
		t.Fatal(err)
	}
	completed := signUp(t, signup, input())
	for _, call := range []struct {
		execute func(context.Context, uuid.UUID, string) error
		userID  string
	}{
		{completion(db, noListings{}).Execute, completed.String()},
		{completion(db, noListings{}).Execute, expired.String()},
		{rejection(db).Execute, completed.String()},
		{rejection(db).Execute, uuid.NewString()},
		{completion(db, noListings{}).Execute, uuid.NewString()},
	} {
		if err := call.execute(t.Context(), newMessageID(t), call.userID); err != nil {
			t.Fatal(err)
		}
	}
	assertCompensated(t, db, expired)
	assertCompleted(t, db, completed)
}

func TestMalformedUserIDIsAnError(t *testing.T) {
	db, _ := setup(t)
	for _, execute := range []func(context.Context, uuid.UUID, string) error{
		completion(db, noListings{}).Execute, rejection(db).Execute,
	} {
		if err := execute(t.Context(), newMessageID(t), "nobody"); err == nil {
			t.Error("accepted")
		}
	}
}

func TestReplyRacingTheSweeperEndsOneWay(t *testing.T) {
	db, signup := setup(t)
	signup.Deadline = 0
	for range 20 {
		id := signUp(t, signup, input())
		var wg sync.WaitGroup
		wg.Go(func() {
			if err := completion(db, noListings{}).Execute(context.Background(), newMessageID(t), id.String()); err != nil {
				t.Error(err)
			}
		})
		wg.Go(func() {
			if err := expiry(db).Execute(context.Background()); err != nil {
				t.Error(err)
			}
		})
		wg.Wait()
		if sagaStatus(t, db, id) == domain.SagaCompleted {
			assertCompleted(t, db, id)
		} else {
			assertCompensated(t, db, id)
		}
	}
}
