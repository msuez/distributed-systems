package rpc_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	"distributed-systems/platform/libs/go/rpc"
)

const key = "key-0123456789abcdef"

type fakeConn struct {
	grpc.ClientConnInterface
	keys    []string
	at      []time.Time
	handler func(ctx context.Context, attempt int) error
}

func (f *fakeConn) Invoke(ctx context.Context, _ string, _, reply any, _ ...grpc.CallOption) error {
	md, _ := metadata.FromOutgoingContext(ctx)
	f.keys = append(f.keys, md.Get("idempotency-key")...)
	f.at = append(f.at, time.Now())
	if err := f.handler(ctx, len(f.at)); err != nil {
		return err
	}
	reply.(*authv1.SignupResponse).UserId = "u1"
	return nil
}

func failing(code codes.Code) func(context.Context, int) error {
	return func(context.Context, int) error { return status.Error(code, "boom") }
}

func newClient(f *fakeConn) *rpc.Client {
	return rpc.NewClient(map[string]grpc.ClientConnInterface{"auth": f})
}

func signup(c *rpc.Client, idempotencyKey string) (*authv1.SignupResponse, error) {
	return rpc.Request[*authv1.SignupResponse](context.Background(), c, "auth:signup", &authv1.SignupRequest{}, idempotencyKey)
}

func TestRetriesTransientFailureWithSameKey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeConn{handler: func(_ context.Context, n int) error {
			if n < 3 {
				return status.Error(codes.Unavailable, "boom")
			}
			return nil
		}}
		res, err := signup(newClient(f), key)
		if err != nil || res.GetUserId() != "u1" {
			t.Fatalf("got %v, %v", res, err)
		}
		if len(f.keys) != 3 || f.keys[0] != key || f.keys[2] != key {
			t.Fatalf("keys = %v", f.keys)
		}
		for i, limit := range []time.Duration{100 * time.Millisecond, 200 * time.Millisecond} {
			if gap := f.at[i+1].Sub(f.at[i]); gap > limit {
				t.Errorf("backoff %d = %v, want at most %v", i, gap, limit)
			}
		}
	})
}

func TestAttemptsPerErrorCode(t *testing.T) {
	for code, want := range map[codes.Code]int{codes.Unavailable: 3, codes.AlreadyExists: 1} {
		synctest.Test(t, func(t *testing.T) {
			f := &fakeConn{handler: failing(code)}
			_, err := signup(newClient(f), key)
			if status.Code(err) != code || len(f.at) != want {
				t.Fatalf("got %v after %d attempts, want %v after %d", err, len(f.at), code, want)
			}
		})
	}
}

func TestRefusesKeyedMethodWithoutKey(t *testing.T) {
	f := &fakeConn{handler: func(context.Context, int) error { return nil }}
	_, err := signup(newClient(f), "")
	if status.Code(err) != codes.InvalidArgument || len(f.at) != 0 {
		t.Fatalf("got %v after %d attempts", err, len(f.at))
	}
}

func TestDeadlineBoundsAttemptsAndCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var attemptLimit time.Duration
		f := &fakeConn{handler: func(ctx context.Context, n int) error {
			if deadline, ok := ctx.Deadline(); ok && n == 1 {
				attemptLimit = time.Until(deadline)
			}
			select {
			case <-ctx.Done():
			case <-time.After(time.Minute):
			}
			return status.FromContextError(ctx.Err()).Err()
		}}
		start := time.Now()
		_, err := signup(newClient(f), key)
		if status.Code(err) != codes.DeadlineExceeded {
			t.Errorf("got %v", err)
		}
		if elapsed := time.Since(start); elapsed > 3*time.Second {
			t.Errorf("call took %v", elapsed)
		}
		if attemptLimit != time.Second {
			t.Errorf("attempt limit = %v", attemptLimit)
		}
	})
}

func TestCircuitOpensAndRecovers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeConn{handler: failing(codes.Unavailable)}
		c := newClient(f)
		for range 30 {
			_, _ = signup(c, key)
		}
		whenOpen := len(f.at)
		if whenOpen >= 30 {
			t.Fatalf("circuit never opened after %d attempts", whenOpen)
		}
		f.handler = func(context.Context, int) error { return nil }
		if _, err := signup(c, key); status.Code(err) != codes.Unavailable || len(f.at) != whenOpen {
			t.Fatalf("open circuit let a call through: %v", err)
		}
		time.Sleep(10*time.Second + time.Millisecond)
		if _, err := signup(c, key); err != nil {
			t.Fatalf("probe failed: %v", err)
		}
	})
}

func TestCancelledProbeKeepsCircuitOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeConn{handler: failing(codes.Unavailable)}
		c := newClient(f)
		for range 30 {
			_, _ = signup(c, key)
		}
		time.Sleep(10*time.Second + time.Millisecond)
		ctx, cancel := context.WithCancel(t.Context())
		f.handler = func(ctx context.Context, _ int) error {
			cancel()
			<-ctx.Done()
			return status.FromContextError(ctx.Err()).Err()
		}
		_, _ = rpc.Request[*authv1.SignupResponse](ctx, c, "auth:signup", &authv1.SignupRequest{}, key)
		before := len(f.at)
		f.handler = failing(codes.Unavailable)
		_, _ = signup(c, key)
		if len(f.at) != before {
			t.Fatalf("cancelled probe closed the circuit: %d more attempts", len(f.at)-before)
		}
	})
}
