//go:build integration

package cache_test

import (
	"context"
	"testing"
	"time"
)

func TestInvalidationDuringALoadLeavesNothingStale(t *testing.T) {
	for name, samePod := range map[string]bool{"same pod": true, "other pod": false} {
		t.Run(name, func(t *testing.T) {
			a, b := pods(t)
			invalidator := b
			if samePod {
				invalidator = a
			}
			key := newKey()
			started, release, done := make(chan struct{}), make(chan struct{}), make(chan value, 1)
			go func() {
				got, _ := a.Get(t.Context(), key, func(context.Context) (value, error) {
					close(started)
					<-release
					return value{"old"}, nil
				})
				done <- got
			}()
			<-started
			// The source changes here, then the writer invalidates.
			if err := invalidator.Invalidate(t.Context(), key); err != nil {
				t.Fatal(err)
			}
			fresh := func(context.Context) (value, error) { return value{"new"}, nil }
			// The deadline fails the test, instead of hanging it, if this reader joins the old load.
			bounded, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			later, err := invalidator.Get(bounded, key, fresh)
			if err != nil || later.Name != "new" {
				t.Errorf("reader after the invalidation got %v, %v", later, err)
			}
			close(release)
			<-done
			for _, pod := range []interface {
				Get(context.Context, string, func(context.Context) (value, error)) (value, error)
			}{a, b} {
				got, err := pod.Get(t.Context(), key, fresh)
				if err != nil || got.Name != "new" {
					t.Errorf("after the old load finished got %v, %v", got, err)
				}
			}
		})
	}
}
