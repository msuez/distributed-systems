//go:build integration

package infrastructure_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
)

func TestResetSetsThePasswordAndEndsTheSessions(t *testing.T) {
	db, signup := setup(t)
	user, token := sendLink(t, db, signup)
	ask(t, db, user)
	useCase, key := resetPassword(db, &countingHasher{}), uuid.NewString()
	in := application.ResetPasswordInput{Token: token, Password: newPassword}
	// The repeat succeeds although the token is used by then, and changes nothing more.
	for i, wantReplay := range []bool{false, true} {
		replayed, err := useCase.Execute(t.Context(), key, in)
		if err != nil || replayed != wantReplay {
			t.Fatalf("call %d: replayed=%v err=%v", i, replayed, err)
		}
	}
	if !matches(t, db, user.id, newPassword) || matches(t, db, user.id, input().Password) {
		t.Error("the password was not replaced")
	}
	if got := sessionVersion(t, db, user.id); got != "2" {
		t.Errorf("session version %s, want 2", got)
	}
	open := scalar(t, db, tokenRows+" AND used_at IS NULL", user.id)
	if open != "0" || pendingRequests(t, db, user.id) != "0" {
		t.Errorf("%s open tokens, %s pending requests", open, pendingRequests(t, db, user.id))
	}
	in.Password = "yet another passphrase"
	if _, err := useCase.Execute(t.Context(), key, in); !errors.Is(err, application.ErrKeyReused) {
		t.Errorf("same key, another password: %v", err)
	}
}

func TestEveryBadTokenIsRefusedAlikeAndWithoutHashing(t *testing.T) {
	db, signup := setup(t)
	_, used := sendLink(t, db, signup)
	if err := reset(t, db, used); err != nil {
		t.Fatal(err)
	}
	twice, first := sendLink(t, db, signup)
	exec(t, db, "UPDATE recovery_tokens SET created_at = created_at - interval '6 minutes' WHERE user_id = ?", twice.id)
	ask(t, db, twice)
	second := &recorder{}
	deliver(t, db, second)
	if err := reset(t, db, command0(t, second.sent[0]).GetRescueToken()); err != nil {
		t.Fatal(err)
	}
	expiredUser, expired := sendLink(t, db, signup)
	exec(t, db, "UPDATE recovery_tokens SET expires_at = now() - interval '1 second' WHERE user_id = ?", expiredUser.id)
	goneUser, gone := sendLink(t, db, signup)
	exec(t, db, "UPDATE users SET status = 'pending' WHERE id = ?", goneUser.id)
	for name, token := range map[string]string{
		"unknown": domain.NewRescueToken(), "empty": "", "used": used, "other link used": first,
		"expired": expired, "user not active": gone,
	} {
		hasher, key := &countingHasher{}, uuid.NewString()
		in := application.ResetPasswordInput{Token: token, Password: newPassword}
		_, err := resetPassword(db, hasher).Execute(t.Context(), key, in)
		// The very same value: nothing is added that could tell the cases apart.
		if err != domain.ErrRescueTokenInvalid { //nolint:errorlint // see above
			t.Errorf("%s: got %v", name, err)
		}
		if n := hasher.calls.Load(); n != 0 {
			t.Errorf("%s: hashed %d times", name, n)
		}
		if n := scalar(t, db, "SELECT count(*) FROM idempotency_keys WHERE key = ?", key); n != "0" {
			t.Errorf("%s: a failure was stored", name)
		}
	}
}

func TestAWeakPasswordLeavesTheTokenUsable(t *testing.T) {
	db, signup := setup(t)
	_, token := sendLink(t, db, signup)
	hasher, key := &countingHasher{}, uuid.NewString()
	var invalid domain.ValidationError
	in := application.ResetPasswordInput{Token: token, Password: "short"}
	if _, err := resetPassword(db, hasher).Execute(t.Context(), key, in); !errors.As(err, &invalid) || hasher.calls.Load() != 0 {
		t.Fatalf("got %v after %d hashes", err, hasher.calls.Load())
	}
	if err := reset(t, db, token); err != nil {
		t.Errorf("the token no longer works: %v", err)
	}
}
