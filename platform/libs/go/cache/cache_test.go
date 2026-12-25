package cache_test

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"distributed-systems/platform/libs/go/cache"
)

func TestSecondReadIsServedFromRedis(t *testing.T) {
	c := cache.New[value](client(t, "redis://"+miniredis.RunT(t).Addr()), time.Minute)
	var calls atomic.Int32
	key := newKey()
	for range 2 {
		got, err := c.Get(t.Context(), key, loader(&calls, "Ada"))
		if err != nil || got.Name != "Ada" {
			t.Fatalf("got %v, %v", got, err)
		}
	}
	if calls.Load() != 1 {
		t.Errorf("loads = %d, want 1", calls.Load())
	}
}

func TestExpiredEntryIsLoadedAgain(t *testing.T) {
	server := miniredis.RunT(t)
	c := cache.New[value](client(t, "redis://"+server.Addr()), time.Minute)
	var calls atomic.Int32
	key := newKey()
	for range 2 {
		if _, err := c.Get(t.Context(), key, loader(&calls, "Ada")); err != nil {
			t.Fatal(err)
		}
		server.FastForward(2 * time.Minute)
	}
	if calls.Load() != 2 {
		t.Errorf("loads = %d, want 2", calls.Load())
	}
}

func TestInvalidateReportsARedisFailure(t *testing.T) {
	server := miniredis.RunT(t)
	c := cache.New[value](client(t, "redis://"+server.Addr()), time.Minute)
	server.Close()
	if err := c.Invalidate(t.Context(), newKey()); err == nil {
		t.Error("want an error")
	}
}

func TestPanicInLoadBecomesAnError(t *testing.T) {
	c := cache.New[value](client(t, "redis://"+miniredis.RunT(t).Addr()), time.Minute)
	_, err := c.Get(t.Context(), newKey(), panicking)
	if err == nil || errors.Unwrap(err) != nil {
		t.Errorf("got %v", err)
	}
}
