package cache_test

import (
	"context"
	"crypto/rand"
	"sync/atomic"
	"testing"

	"github.com/redis/go-redis/v9"

	"distributed-systems/platform/libs/go/cache"
)

type value struct{ Name string }

func client(t *testing.T, url string) *redis.Client {
	t.Helper()
	rdb, err := cache.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rdb.Close() })
	return rdb
}

func newKey() string { return "cache-test:" + rand.Text() }

// loader counts its calls and returns name.
func loader(calls *atomic.Int32, name string) func(context.Context) (value, error) {
	return func(context.Context) (value, error) {
		calls.Add(1)
		return value{name}, nil
	}
}
