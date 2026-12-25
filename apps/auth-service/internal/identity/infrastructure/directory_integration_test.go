//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

// register signs a user up, gives it status, and removes it after the test.
func register(t *testing.T, db *postgres.DB, signup application.Signup, status domain.Status) uuid.UUID {
	t.Helper()
	created, _, err := signup.Execute(t.Context(), uuid.NewString(), input())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.From(context.Background()).Exec("DELETE FROM users WHERE id = ?", created.UserID) })
	update := db.From(t.Context()).Exec("UPDATE users SET status = ? WHERE id = ?", string(status), created.UserID)
	if update.Error != nil {
		t.Fatal(update.Error)
	}
	return created.UserID
}

// walk reads every page and returns the ids in the order they came.
func walk(t *testing.T, directory application.Directory, size int) (ids []uuid.UUID) {
	t.Helper()
	var after uuid.UUID
	for {
		page, err := directory.ListActive(t.Context(), after, size)
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Users) > size || (page.Next != uuid.Nil && len(page.Users) != size) {
			t.Fatalf("page of %d, next %v", len(page.Users), page.Next)
		}
		for _, user := range page.Users {
			if user.Status != domain.StatusActive || user.Name == "" || user.CreatedAt.IsZero() {
				t.Fatalf("listed %+v", user)
			}
			ids = append(ids, user.ID)
		}
		if after = page.Next; after == uuid.Nil {
			return ids
		}
	}
}

func TestListingPagesThroughActiveUsersNewestFirst(t *testing.T) {
	db, signup := setup(t)
	older := register(t, db, signup, domain.StatusActive)
	pending := register(t, db, signup, domain.StatusPending)
	rejected := register(t, db, signup, domain.StatusRejected)
	newer := register(t, db, signup, domain.StatusActive)
	// Other users may be in the database, so only the relative order of these is checked.
	ids := walk(t, infrastructure.Directory{DB: db}, 2)
	first, second := slices.Index(ids, newer), slices.Index(ids, older)
	if first < 0 || second <= first || slices.Contains(ids, pending) || slices.Contains(ids, rejected) {
		t.Errorf("newer at %d, older at %d of %d", first, second, len(ids))
	}
	sorted := slices.Clone(ids)
	slices.SortFunc(sorted, func(a, b uuid.UUID) int { return -slices.Compare(a[:], b[:]) })
	if !slices.Equal(ids, slices.Compact(sorted)) {
		t.Error("pages overlap or are not newest first")
	}
}

func TestLastFullPageHasNoNext(t *testing.T) {
	db, signup := setup(t)
	oldest := register(t, db, signup, domain.StatusActive)
	register(t, db, signup, domain.StatusActive)
	ids := walk(t, infrastructure.Directory{DB: db}, 50)
	// Start right before the last user, so that exactly one remains for a page of one.
	if len(ids) < 2 || !slices.Contains(ids, oldest) {
		t.Fatalf("listed %d", len(ids))
	}
	page, err := infrastructure.Directory{DB: db}.ListActive(t.Context(), ids[len(ids)-2], 1)
	if err != nil || len(page.Users) != 1 || page.Next != uuid.Nil {
		t.Errorf("got %d users, next %v, %v", len(page.Users), page.Next, err)
	}
}

func TestFindReturnsUsersInAnyStatus(t *testing.T) {
	db, signup := setup(t)
	directory := infrastructure.Directory{DB: db}
	for _, status := range []domain.Status{domain.StatusActive, domain.StatusPending, domain.StatusRejected} {
		id := register(t, db, signup, status)
		got, err := directory.Find(t.Context(), id)
		active := status == domain.StatusActive
		if err != nil || got.ID != id || got.Status != status || (got.Name == "Ada") != active || got.CreatedAt.IsZero() == active {
			t.Errorf("%s: got %+v, %v", status, got, err)
		}
	}
	if _, err := directory.Find(t.Context(), uuid.New()); !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("unknown: %v", err)
	}
}

func TestDirectoryReportsADatabaseOutage(t *testing.T) {
	db, cut := cuttableDB(t)
	cut()
	directory := infrastructure.Directory{DB: db}
	_, list := directory.ListActive(t.Context(), uuid.Nil, 1)
	_, find := directory.Find(t.Context(), uuid.New())
	for _, err := range []error{list, find} {
		if !errors.Is(err, application.ErrUnavailable) {
			t.Errorf("got %v, want ErrUnavailable", err)
		}
	}
}
