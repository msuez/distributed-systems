//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
)

func TestOneOfTwoResetsWithOneTokenWins(t *testing.T) {
	db, signup := setup(t)
	user, token := sendLink(t, db, signup)
	// Both pass the early check before either commits.
	var hashing sync.WaitGroup
	hashing.Add(2)
	hasher := &countingHasher{during: func() { hashing.Done(); hashing.Wait() }}
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = resetPassword(db, hasher).Execute(context.Background(), uuid.NewString(),
				application.ResetPasswordInput{Token: token, Password: newPassword})
		})
	}
	wg.Wait()
	won, lost := errs[0], errs[1]
	if won != nil {
		won, lost = lost, won
	}
	if won != nil || !errors.Is(lost, domain.ErrRescueTokenInvalid) || sessionVersion(t, db, user.id) != "2" {
		t.Errorf("errors %v, session version %s", errs, sessionVersion(t, db, user.id))
	}
}

// A reset that starts while the worker issues another token waits for it, and then uses up both.
func TestResetWaitsForTheWorker(t *testing.T) {
	db, signup := setup(t)
	user, token := sendLink(t, db, signup)
	exec(t, db, "UPDATE recovery_tokens SET created_at = created_at - interval '6 minutes' WHERE user_id = ?", user.id)
	ask(t, db, user)
	result := make(chan error, 1)
	broker := &recorder{after: func() error {
		go func() { result <- reset(t, db, token) }()
		time.Sleep(300 * time.Millisecond)
		return nil
	}}
	deliver(t, db, broker)
	err := <-result
	if open := scalar(t, db, tokenRows+" AND used_at IS NULL", user.id); err != nil || open != "0" {
		t.Errorf("err %v, %s tokens still open", err, open)
	}
}

// slowCancel lets the worker start after the reset has locked everything it needs.
type slowCancel struct {
	infrastructure.RecoveryRequests
	before func()
}

func (c slowCancel) Cancel(ctx context.Context, userID uuid.UUID) error {
	c.before()
	return c.RecoveryRequests.Cancel(ctx, userID)
}

func TestWorkerWaitsForAResetAndSendsNothing(t *testing.T) {
	db, signup := setup(t)
	user, token := sendLink(t, db, signup)
	exec(t, db, "UPDATE recovery_tokens SET created_at = created_at - interval '6 minutes' WHERE user_id = ?", user.id)
	ask(t, db, user)
	broker, worked := &recorder{}, make(chan error, 1)
	useCase := resetPassword(db, &countingHasher{})
	useCase.Requests = slowCancel{infrastructure.RecoveryRequests{DB: db}, func() {
		go func() {
			_, err := sendRecovery(db, broker).Execute(context.Background())
			worked <- err
		}()
		time.Sleep(300 * time.Millisecond)
	}}
	_, err := useCase.Execute(t.Context(), uuid.NewString(), application.ResetPasswordInput{Token: token, Password: newPassword})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-worked:
		if err != nil || len(broker.sent) != 0 {
			t.Errorf("worker err=%v, sent %d links", err, len(broker.sent))
		}
	case <-time.After(10 * time.Second):
		t.Error("the reset did not cancel the pending requests")
	}
}

// slowChange lets the worker start while the reset holds the token and has not written the user yet,
// which is where two different lock orders would deadlock.
type slowChange struct {
	infrastructure.Users
	before func()
}

func (c slowChange) ChangePassword(ctx context.Context, userID uuid.UUID, hash string) error {
	c.before()
	return c.Users.ChangePassword(ctx, userID, hash)
}

func TestResetAndWorkerTakeLocksInTheSameOrder(t *testing.T) {
	db, signup := setup(t)
	user, token := sendLink(t, db, signup)
	exec(t, db, "UPDATE recovery_tokens SET created_at = created_at - interval '6 minutes' WHERE user_id = ?", user.id)
	ask(t, db, user)
	worked := make(chan error, 1)
	useCase := resetPassword(db, &countingHasher{})
	useCase.Users = slowChange{infrastructure.Users{DB: db}, func() {
		go func() {
			_, err := sendRecovery(db, &recorder{}).Execute(context.Background())
			worked <- err
		}()
		time.Sleep(300 * time.Millisecond)
	}}
	_, err := useCase.Execute(t.Context(), uuid.NewString(), application.ResetPasswordInput{Token: token, Password: newPassword})
	if workerErr := <-worked; err != nil || workerErr != nil {
		t.Errorf("reset err=%v, worker err=%v", err, workerErr)
	}
}
