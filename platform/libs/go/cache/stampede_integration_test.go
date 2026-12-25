//go:build integration

package cache_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"distributed-systems/platform/libs/go/cache"
)

// pods returns two caches with their own clients, like two replicas of a service.
func pods(t *testing.T) (a, b *cache.Cache[value]) {
	t.Helper()
	url := os.Getenv("REDIS_URL")
	return cache.New[value](client(t, url), time.Minute), cache.New[value](client(t, url), time.Minute)
}

func TestColdKeyIsLoadedOnceAcrossPods(t *testing.T) {
	a, b := pods(t)
	key := newKey()
	var calls atomic.Int32
	load := func(context.Context) (value, error) {
		calls.Add(1)
		time.Sleep(100 * time.Millisecond)
		return value{"Ada"}, nil
	}
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			pod := a
			if i%2 == 1 {
				pod = b
			}
			if got, err := pod.Get(context.Background(), key, load); err != nil || got.Name != "Ada" {
				t.Errorf("got %v, %v", got, err)
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Errorf("loads = %d, want 1", calls.Load())
	}
}

func TestCrashedLockHolderDoesNotBlockOthersForLong(t *testing.T) {
	a, _ := pods(t)
	rdb, key := client(t, os.Getenv("REDIS_URL")), newKey()
	if err := rdb.Set(t.Context(), key+":lock", "dead-owner", 10*time.Second).Err(); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	start := time.Now()
	got, err := a.Get(t.Context(), key, loader(&calls, "Ada"))
	took := time.Since(start)
	if err != nil || got.Name != "Ada" || took < 100*time.Millisecond || took > 800*time.Millisecond {
		t.Errorf("got %v, %v after %v", got, err, took)
	}
	// Without the lock it must not write: an invalidation could not stop it.
	if n := rdb.Exists(t.Context(), key).Val(); n != 0 {
		t.Error("a caller without the lock stored a value")
	}
}

func TestCancelledCallerDoesNotFailTheOthers(t *testing.T) {
	a, _ := pods(t)
	key := newKey()
	started, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	load := func(ctx context.Context) (value, error) {
		once.Do(func() { close(started) })
		select {
		case <-release:
			return value{"Ada"}, nil
		case <-ctx.Done():
			return value{}, ctx.Err()
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	first, second := make(chan error, 1), make(chan error, 1)
	go func() { _, err := a.Get(ctx, key, load); first <- err }()
	<-started
	go func() { _, err := a.Get(t.Context(), key, load); second <- err }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-first:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("cancelled caller got %v", err)
		}
	case <-time.After(time.Second):
		t.Error("cancelled caller kept waiting")
	}
	close(release)
	if err := <-second; err != nil {
		t.Errorf("other caller got %v", err)
	}
}
