//go:build integration

package infrastructure_test

import (
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

type account struct {
	id    uuid.UUID
	email string
}

// newAccount registers a user and moves it to the given status.
func newAccount(t *testing.T, db *postgres.DB, signup application.Signup, status string) account {
	t.Helper()
	in := input()
	id := signUp(t, signup, in)
	if err := db.From(t.Context()).Exec("UPDATE users SET status = ? WHERE id = ?", status, id).Error; err != nil {
		t.Fatal(err)
	}
	return account{id: id, email: in.Email}
}

func requestRecovery(db *postgres.DB) application.RequestRecovery {
	return application.RequestRecovery{
		Requests:    infrastructure.RecoveryRequests{DB: db},
		Idempotency: infrastructure.Idempotency{DB: db, Secret: []byte("test-secret")},
	}
}

func pendingRequests(t *testing.T, db *postgres.DB, userID uuid.UUID) string {
	t.Helper()
	return scalar(t, db, "SELECT count(*) FROM recovery_requests WHERE user_id = ?", userID)
}
