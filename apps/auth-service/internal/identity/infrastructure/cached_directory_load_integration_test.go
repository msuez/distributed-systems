//go:build integration

package infrastructure_test

import (
	"context"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
)

// slow answers late, so that concurrent reads overlap.
type slow struct {
	application.Directory
	lists atomic.Int32
}

func (s *slow) ListActive(context.Context, uuid.UUID, int) (application.UserPage, error) {
	s.lists.Add(1)
	time.Sleep(100 * time.Millisecond)
	return application.UserPage{}, nil
}

func TestConcurrentListsShareOneReadWithoutRedis(t *testing.T) {
	source := &slow{}
	cached := infrastructure.NewCachedDirectory(source, redisAt(t, "redis://127.0.0.1:1"))
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if _, err := cached.ListActive(context.Background(), uuid.Nil, 20); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := source.lists.Load(); n != 1 {
		t.Errorf("database reads = %d, want 1", n)
	}
}

// Anyone can make up cursors, so caching their pages would let anyone fill Redis.
func TestOnlyTheFirstPageIsCached(t *testing.T) {
	source := &slow{}
	rdb := redisAt(t, os.Getenv("REDIS_URL"))
	cached := infrastructure.NewCachedDirectory(source, rdb)
	cursor := uuid.New()
	for range 2 {
		if _, err := cached.ListActive(t.Context(), cursor, 20); err != nil {
			t.Fatal(err)
		}
	}
	keys, err := rdb.Keys(t.Context(), "*"+cursor.String()+"*").Result()
	if err != nil || len(keys) != 0 || source.lists.Load() != 2 {
		t.Errorf("keys %v, database reads %d, err %v", keys, source.lists.Load(), err)
	}
}

func TestDirectoryAndActivationWorkWithoutRedis(t *testing.T) {
	db, signup := setup(t)
	source := &counted{Directory: infrastructure.Directory{DB: db}}
	cached := infrastructure.NewCachedDirectory(source, redisAt(t, "redis://127.0.0.1:1"))
	id := register(t, db, signup, domain.StatusPending)
	if err := completion(db, cached).Execute(t.Context(), newMessageID(t), id.String()); err != nil {
		t.Fatal(err)
	}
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
