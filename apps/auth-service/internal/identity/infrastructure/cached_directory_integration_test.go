//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/platform/libs/go/cache"
)

func redisAt(t *testing.T, url string) *redis.Client {
	t.Helper()
	rdb, err := cache.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rdb.Close() })
	return rdb
}

// counted counts the reads that reach the database.
type counted struct {
	application.Directory
	lists, finds int
}

func (c *counted) ListActive(ctx context.Context, after uuid.UUID, limit int) (application.UserPage, error) {
	c.lists++
	return c.Directory.ListActive(ctx, after, limit)
}

func (c *counted) Find(ctx context.Context, id uuid.UUID) (domain.PublicUser, error) {
	c.finds++
	return c.Directory.Find(ctx, id)
}

func newest(t *testing.T, directory application.Directory) uuid.UUID {
	t.Helper()
	page, err := directory.ListActive(t.Context(), uuid.Nil, 1)
	if err != nil || len(page.Users) != 1 {
		t.Fatalf("got %+v, %v", page, err)
	}
	return page.Users[0].ID
}

func TestSignupShowsUpInTheCachedList(t *testing.T) {
	db, signup := setup(t)
	source := &counted{Directory: infrastructure.Directory{DB: db}}
	cached := infrastructure.NewCachedDirectory(source, redisAt(t, os.Getenv("REDIS_URL")))
	signup.Listings = cached
	first := register(t, db, signup, domain.StatusActive)
	for range 2 {
		if got := newest(t, cached); got != first {
			t.Fatalf("newest = %v, want %v", got, first)
		}
	}
	if source.lists != 1 {
		t.Fatalf("database reads = %d, want 1", source.lists)
	}
	second := register(t, db, signup, domain.StatusActive)
	if got := newest(t, cached); got != second || source.lists != 2 {
		t.Errorf("newest = %v, want %v, reads %d", got, second, source.lists)
	}
}

func TestProfilesAreCachedAndUnknownUsersAreNot(t *testing.T) {
	db, signup := setup(t)
	source := &counted{Directory: infrastructure.Directory{DB: db}}
	rdb := redisAt(t, os.Getenv("REDIS_URL"))
	cached := infrastructure.NewCachedDirectory(source, rdb)
	id := register(t, db, signup, domain.StatusActive)
	var found [2]domain.PublicUser
	for i := range found {
		var err error
		if found[i], err = cached.Find(t.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
	if source.finds != 1 || found[0].Name != found[1].Name || !found[0].CreatedAt.Equal(found[1].CreatedAt) {
		t.Errorf("reads %d, got %+v and %+v", source.finds, found[0], found[1])
	}
	stored, err := rdb.Get(t.Context(), "auth:users:v1:user:"+id.String()).Result()
	if err != nil || strings.Contains(stored, "@") || strings.Contains(stored, "argon2") {
		t.Errorf("stored %q, %v", stored, err)
	}
	unknown := uuid.New()
	for range 2 {
		if _, err := cached.Find(t.Context(), unknown); !errors.Is(err, domain.ErrUserNotFound) {
			t.Fatalf("got %v", err)
		}
	}
	if source.finds != 3 {
		t.Errorf("reads = %d, want 3: unknown users are not cached", source.finds)
	}
}

func TestDirectoryAndSignupWorkWithoutRedis(t *testing.T) {
	db, signup := setup(t)
	source := &counted{Directory: infrastructure.Directory{DB: db}}
	cached := infrastructure.NewCachedDirectory(source, redisAt(t, "redis://127.0.0.1:1"))
	signup.Listings = cached
	id := register(t, db, signup, domain.StatusActive)
	for range 2 {
		newest(t, cached)
		if got, err := cached.Find(t.Context(), id); err != nil || got.ID != id {
			t.Fatalf("got %v, %v", got.ID, err)
		}
	}
	if source.lists != 2 || source.finds != 2 {
		t.Errorf("reads = %d and %d, want 2 and 2", source.lists, source.finds)
	}
}
