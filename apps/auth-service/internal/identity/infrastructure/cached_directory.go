package infrastructure

import (
	"context"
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
	// The version changes when the cached shape does, so old entries are not read back.
	directoryPrefix = "auth:users:v1:"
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
		pages:      cache.New[application.UserPage](rdb, listTTL),
		profiles:   cache.New[domain.PublicUser](rdb, profileTTL),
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
		// Without a generation a page could outlive the registration that changes it.
		slog.WarnContext(ctx, "cache unavailable", "operation", "generation", "error", err)
		return c.pages.Share(ctx, fmt.Sprintf("list:%d", limit), load)
	}
	return c.pages.Get(ctx, fmt.Sprintf("%slist:%s:%d", directoryPrefix, generation, limit), load)
}

// Find implements application.Directory. An unknown user is an error, so it is not cached.
func (c *CachedDirectory) Find(ctx context.Context, id uuid.UUID) (domain.PublicUser, error) {
	return c.profiles.Get(ctx, directoryPrefix+"user:"+id.String(), func(ctx context.Context) (domain.PublicUser, error) {
		return c.next.Find(ctx, id)
	})
}

// Expire implements application.Listings by making every cached page unreachable.
func (c *CachedDirectory) Expire(ctx context.Context) {
	if err := c.generation.Replace(ctx); err != nil {
		slog.WarnContext(ctx, "user list stays cached until it expires", "error", err)
	}
}
