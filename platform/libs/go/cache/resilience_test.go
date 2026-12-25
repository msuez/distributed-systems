package cache_test

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"distributed-systems/platform/libs/go/cache"
)

func panicking(context.Context) (value, error) { panic("boom") }

// silentServer accepts connections and never answers.
func silentServer(t *testing.T) string {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var open []net.Conn
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			open = append(open, conn)
			mu.Unlock()
		}
	}()
	t.Cleanup(func() {
		_ = listener.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, conn := range open {
			_ = conn.Close()
		}
	})
	return listener.Addr().String()
}

func TestReadsStayFastWithoutRedis(t *testing.T) {
	for name, addr := range map[string]string{"refused": "127.0.0.1:1", "silent": silentServer(t)} {
		t.Run(name, func(t *testing.T) {
			rdb := client(t, "redis://"+addr)
			c := cache.New[value](rdb, time.Minute)
			var calls atomic.Int32
			var wg sync.WaitGroup
			start := time.Now()
			for range 100 {
				wg.Go(func() {
					got, err := c.Get(context.Background(), "key", func(ctx context.Context) (value, error) {
						time.Sleep(100 * time.Millisecond)
						return loader(&calls, "Ada")(ctx)
					})
					if err != nil || got.Name != "Ada" {
						t.Errorf("got %v, %v", got, err)
					}
				})
			}
			wg.Wait()
			if n := calls.Load(); n != 1 {
				t.Errorf("loads = %d, want 1: callers of one process share it", n)
			}
			if _, err := cache.NewGeneration(rdb, "generation").Current(t.Context()); err == nil {
				t.Error("generation: want an error")
			}
			if took := time.Since(start); took > 700*time.Millisecond {
				t.Errorf("took %v", took)
			}
		})
	}
}

func TestAStuckLoadEnds(t *testing.T) {
	c := cache.New[value](client(t, "redis://127.0.0.1:1"), time.Minute)
	ended := make(chan error, 1)
	go func() {
		_, err := c.Get(context.Background(), "key", func(ctx context.Context) (value, error) {
			<-ctx.Done()
			return value{}, ctx.Err()
		})
		ended <- err
	}()
	select {
	case err := <-ended:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Error("the load never ended")
	}
}
