package application_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
)

func TestGetProfileReturnsTheUserOfACurrentSession(t *testing.T) {
	user := domain.User{ID: uuid.New(), Name: "Ada", Status: domain.StatusActive, SessionVersion: 3}
	got, err := application.GetProfile{Users: accounts{user: user}}.Execute(t.Context(), user.ID.String(), 3)
	if err != nil || got != user {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestGetProfileRefusesAStaleOrUnknownSession(t *testing.T) {
	user := domain.User{ID: uuid.New(), Status: domain.StatusActive, SessionVersion: 3}
	pending := user
	pending.Status = domain.StatusPending
	for name, c := range map[string]struct {
		stored  domain.User
		id      string
		version int32
	}{
		"not a UUID":    {user, "42", 3},
		"missing user":  {user, uuid.NewString(), 3},
		"inactive user": {pending, user.ID.String(), 3},
		"old version":   {user, user.ID.String(), 2},
		"newer version": {user, user.ID.String(), 4},
	} {
		got, err := application.GetProfile{Users: accounts{user: c.stored}}.Execute(t.Context(), c.id, c.version)
		if !errors.Is(err, domain.ErrUnauthenticated) || got != (domain.User{}) {
			t.Errorf("%s: got %+v, %v", name, got, err)
		}
	}
}

func TestGetProfileReportsAnOutageAsSuch(t *testing.T) {
	get := application.GetProfile{Users: accounts{err: application.ErrUnavailable}}
	if _, err := get.Execute(t.Context(), uuid.NewString(), 1); !errors.Is(err, application.ErrUnavailable) {
		t.Fatalf("got %v", err)
	}
}
