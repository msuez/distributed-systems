package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/platform/libs/go/cache"
)

const (
	// The version changes when what may be cached does, so entries of another version are not read.
	// v1 also held profiles that were not active.
	directoryPrefix = "auth:users:v2:"
	listTTL         = time.Minute
	profileTTL      = 5 * time.Minute
)

// CachedDirectory puts Redis in front of a directory. It holds public profiles only.
type CachedDirectory struct {
	next       application.Directory
	generation cache.Generation
	pages      *cache.Cache[application.UserPage]
	profiles   *cache.Cache[domain.PublicUser]
}

// NewCachedDirectory wraps next.
func NewCachedDirectory(next application.Directory, rdb *redis.Client) *CachedDirectory {
	return &CachedDirectory{
		next:       next,
		generation: cache.NewGeneration(rdb, directoryPrefix+"generation"),
		pages:      cache.New[application.UserPage](rdb, listTTL).Named("directory.list"),
		profiles:   cache.New[domain.PublicUser](rdb, profileTTL).Named("directory.profile"),
	}
}

// ListActive implements application.Directory. Only the first page is cached: it is the one most
// people read, and anyone can make up cursors, which would let them fill Redis.
func (c *CachedDirectory) ListActive(ctx context.Context, after uuid.UUID, limit int) (application.UserPage, error) {
	if after != uuid.Nil {
		return c.next.ListActive(ctx, after, limit)
	}
	load := func(ctx context.Context) (application.UserPage, error) {
		return c.next.ListActive(ctx, after, limit)
	}
	generation, err := c.generation.Current(ctx)
	if err != nil {
		// Without a generation a page could outlive the activation that changes it.
		slog.WarnContext(ctx, "cache unavailable", "operation", "generation", "error", err)
		return c.pages.Share(ctx, fmt.Sprintf("list:%d", limit), load)
	}
	return c.pages.Get(ctx, fmt.Sprintf("%slist:%s:%d", directoryPrefix, generation, limit), load)
}

// notCacheableError carries a profile past the cache, which keeps no result of a failed load.
type notCacheableError struct{ user domain.PublicUser }

func (notCacheableError) Error() string { return "profile is not cached" }

// Find implements application.Directory. Only active profiles are cached: no other change
// follows activation, so no profile ever has to be removed. An unknown user is an error, so it
// is not cached either.
func (c *CachedDirectory) Find(ctx context.Context, id uuid.UUID) (domain.PublicUser, error) {
	user, err := c.profiles.Get(ctx, directoryPrefix+"user:"+id.String(), func(ctx context.Context) (domain.PublicUser, error) {
		user, err := c.next.Find(ctx, id)
		if err == nil && user.Status != domain.StatusActive {
			err = notCacheableError{user}
		}
		return user, err
	})
	var skipped notCacheableError
	if errors.As(err, &skipped) {
		return skipped.user, nil
	}
	return user, err
}

// Expire implements application.Listings by making every cached page unreachable.
func (c *CachedDirectory) Expire(ctx context.Context) {
	if err := c.generation.Replace(ctx); err != nil {
		slog.WarnContext(ctx, "user list stays cached until it expires", "error", err)
	}
}
