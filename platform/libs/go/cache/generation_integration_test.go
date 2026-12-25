//go:build integration

package cache_test

import (
	"context"
	"os"
	"sync"
	"testing"

	"distributed-systems/platform/libs/go/cache"
)

func TestGeneration(t *testing.T) {
	rdb, key := client(t, os.Getenv("REDIS_URL")), newKey()
	t.Cleanup(func() { rdb.Del(context.Background(), key) })
	generation := cache.NewGeneration(rdb, key)
	current := func() string {
		token, err := generation.Current(context.Background())
		if err != nil || token == "" {
			t.Errorf("current = %q, %v", token, err)
		}
		return token
	}
	tokens := make([]string, 20)
	var wg sync.WaitGroup
	for i := range tokens {
		wg.Go(func() { tokens[i] = current() })
	}
	wg.Wait()
	for _, token := range tokens {
		if token != tokens[0] {
			t.Fatalf("first readers disagree: %q and %q", tokens[0], token)
		}
	}
	if err := generation.Replace(t.Context()); err != nil {
		t.Fatal(err)
	}
	replaced := current()
	if replaced == tokens[0] || current() != replaced {
		t.Errorf("after replace: %q, before %q", replaced, tokens[0])
	}
	// A token lost to eviction or a restart never comes back.
	rdb.Del(t.Context(), key)
	if again := current(); again == replaced || again == tokens[0] {
		t.Errorf("lost token returned: %q", again)
	}
}
