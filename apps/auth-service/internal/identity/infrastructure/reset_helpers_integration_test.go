//go:build integration

package infrastructure_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

const newPassword = "a brand new passphrase"

// countingHasher counts hashes and can run something while the password is being hashed.
type countingHasher struct {
	calls  atomic.Int32
	during func()
}

func (h *countingHasher) Hash(ctx context.Context, password string) (string, error) {
	h.calls.Add(1)
	if h.during != nil {
		h.during()
	}
	return infrastructure.NewArgon2().Hash(ctx, password)
}

func resetPassword(db *postgres.DB, hasher application.Hasher) application.ResetPassword {
	return application.ResetPassword{
		Tokens: infrastructure.RescueTokens{DB: db}, Users: infrastructure.Users{DB: db},
		Requests: infrastructure.RecoveryRequests{DB: db}, Hasher: hasher,
		Idempotency: infrastructure.Idempotency{DB: db, Secret: []byte("test-secret")},
	}
}

func reset(t *testing.T, db *postgres.DB, token string) error {
	t.Helper()
	_, err := resetPassword(db, &countingHasher{}).Execute(t.Context(), uuid.NewString(),
		application.ResetPasswordInput{Token: token, Password: newPassword})
	return err
}

func sessionVersion(t *testing.T, db *postgres.DB, id uuid.UUID) string {
	t.Helper()
	return scalar(t, db, "SELECT session_version FROM users WHERE id = ?", id)
}

func matches(t *testing.T, db *postgres.DB, id uuid.UUID, password string) bool {
	t.Helper()
	hash := scalar(t, db, "SELECT password_hash FROM users WHERE id = ?", id)
	ok, err := infrastructure.NewArgon2().Verify(t.Context(), password, hash)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}
