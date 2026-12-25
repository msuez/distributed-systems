//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
)

func TestSignedUpUserIsFoundByEmailAndID(t *testing.T) {
	db, signup := setup(t)
	in := input()
	created, _, err := signup.Execute(t.Context(), uuid.NewString(), in)
	if err != nil {
		t.Fatal(err)
	}
	users := infrastructure.Users{DB: db}
	byEmail, err := users.FindByEmail(t.Context(), in.Email)
	if err != nil {
		t.Fatal(err)
	}
	byID, err := users.FindByID(t.Context(), created.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if byEmail != byID {
		t.Errorf("by email %v, by id %v", byEmail.ID, byID.ID)
	}
	if byID.ID != created.UserID || byID.Name != "Ada" || byID.Email != in.Email || byID.Status != domain.StatusPending ||
		byID.SessionVersion != 1 || byID.CreatedAt.IsZero() || byID.PasswordHash == "" {
		t.Errorf("found %v %q %v version %d created %v", byID.ID, byID.Name, byID.Status, byID.SessionVersion, byID.CreatedAt)
	}
}

func TestRejectedAndMissingUsersAreNotFound(t *testing.T) {
	db, signup := setup(t)
	in := input()
	created, _, err := signup.Execute(t.Context(), uuid.NewString(), in)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.From(t.Context()).Exec("UPDATE users SET status = 'rejected' WHERE email = ?", in.Email).Error; err != nil {
		t.Fatal(err)
	}
	users := infrastructure.Users{DB: db}
	_, byEmail := users.FindByEmail(t.Context(), in.Email)
	_, byID := users.FindByID(t.Context(), created.UserID)
	_, missing := users.FindByID(t.Context(), uuid.New())
	for _, err := range []error{byEmail, byID, missing} {
		if !errors.Is(err, domain.ErrUserNotFound) {
			t.Errorf("got %v, want ErrUserNotFound", err)
		}
	}
}

func TestReadsSurviveAMigrationThatAddsAColumn(t *testing.T) {
	db, _ := setup(t)
	users := infrastructure.Users{DB: db}
	// One transaction keeps one connection, whose statement cache is what a migration breaks.
	// The rollback removes the column again.
	rollback := errors.New("roll back")
	err := db.InTx(t.Context(), func(ctx context.Context) error {
		if _, err := users.FindByID(ctx, uuid.New()); !errors.Is(err, domain.ErrUserNotFound) {
			t.Fatalf("before: %v", err)
		}
		if err := db.From(ctx).Exec("ALTER TABLE users ADD COLUMN probe integer").Error; err != nil {
			t.Fatal(err)
		}
		if _, err := users.FindByID(ctx, uuid.New()); !errors.Is(err, domain.ErrUserNotFound) {
			t.Errorf("after: got %v, want ErrUserNotFound", err)
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
}
