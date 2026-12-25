//go:build integration

package cache_test

import (
	"context"
	"errors"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"distributed-systems/platform/libs/go/cache"
)

func TestFailedLoadIsNotCached(t *testing.T) {
	a, b := pods(t)
	key, broken := newKey(), errors.New("broken")
	_, err := a.Get(t.Context(), key, func(context.Context) (value, error) { return value{}, broken })
	if !errors.Is(err, broken) {
		t.Fatalf("got %v", err)
	}
	var calls atomic.Int32
	start := time.Now()
	got, err := b.Get(t.Context(), key, loader(&calls, "Ada"))
	// The failed loader released its lock, so nobody waits for it.
	if err != nil || got.Name != "Ada" || calls.Load() != 1 || time.Since(start) > 100*time.Millisecond {
		t.Errorf("got %v, %v after %v", got, err, time.Since(start))
	}
}

func TestCorruptValueCountsAsAMiss(t *testing.T) {
	a, _ := pods(t)
	rdb, key := client(t, os.Getenv("REDIS_URL")), newKey()
	if err := rdb.Set(t.Context(), key, "{not json", time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	for range 2 {
		got, err := a.Get(t.Context(), key, loader(&calls, "Ada"))
		if err != nil || got.Name != "Ada" {
			t.Fatalf("got %v, %v", got, err)
		}
	}
	if calls.Load() != 1 {
		t.Errorf("loads = %d, want 1: the value was not replaced", calls.Load())
	}
}

func TestTTLHasBoundedJitter(t *testing.T) {
	rdb := client(t, os.Getenv("REDIS_URL"))
	c := cache.New[value](rdb, time.Minute)
	seen := map[int64]bool{}
	var calls atomic.Int32
	for range 30 {
		key := newKey()
		if _, err := c.Get(t.Context(), key, loader(&calls, "Ada")); err != nil {
			t.Fatal(err)
		}
		ttl := rdb.PTTL(t.Context(), key).Val()
		if ttl < 53*time.Second || ttl > 66*time.Second {
			t.Fatalf("ttl = %v", ttl)
		}
		seen[ttl.Milliseconds()/1000] = true
	}
	if len(seen) < 3 {
		t.Errorf("ttls are not spread: %v", seen)
	}
}
