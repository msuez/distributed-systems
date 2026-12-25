//go:build integration

package infrastructure_test

import (
	"context"
	"slices"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

func assertCompleted(t *testing.T, db *postgres.DB, id uuid.UUID) {
	t.Helper()
	user, saga, commands := userStatus(t, db, id), sagaStatus(t, db, id), commandTypes(t, db, id)
	if user != domain.StatusActive || saga != domain.SagaCompleted || !slices.Equal(commands, []string{createContact}) {
		t.Errorf("user %q, saga %q, commands %v, want completed", user, saga, commands)
	}
	if personalData(t, db, id) == "" {
		t.Error("an active user lost its data")
	}
}

func assertCompensated(t *testing.T, db *postgres.DB, id uuid.UUID) {
	t.Helper()
	user, saga, commands := userStatus(t, db, id), sagaStatus(t, db, id), commandTypes(t, db, id)
	if user != domain.StatusRejected || saga != domain.SagaCompensated ||
		!slices.Equal(commands, []string{createContact, deleteContact}) {
		t.Errorf("user %q, saga %q, commands %v, want compensated", user, saga, commands)
	}
	if personalData(t, db, id) != "" {
		t.Error("personal data of a rejected user was kept")
	}
}

type countedListings struct{ expired int }

func (c *countedListings) Expire(context.Context) { c.expired++ }

func signin(t *testing.T, db *postgres.DB, in application.SignupInput) error {
	t.Helper()
	signin := application.Signin{
		Users: infrastructure.Users{DB: db}, Passwords: infrastructure.NewArgon2(), Tokens: anyToken{},
	}
	_, err := signin.Execute(t.Context(), application.SigninInput{Email: in.Email, Password: in.Password})
	return err
}

type anyToken struct{}

func (anyToken) Issue(uuid.UUID, int32) (application.AccessToken, error) {
	return application.AccessToken{Value: "token"}, nil
}
