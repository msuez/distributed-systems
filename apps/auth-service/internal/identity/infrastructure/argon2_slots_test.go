package infrastructure

import (
	"context"
	"errors"
	"runtime"
	"testing"
)

func TestParallelHashesDoNotGrowWithTheMachine(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(64))
	if got := cap(NewArgon2().slots); got != 4 {
		t.Fatalf("got %d parallel hashes on 64 CPUs, want 4", got)
	}
}

func TestVerifySharesTheConcurrencyLimit(t *testing.T) {
	hasher := NewArgon2()
	for range cap(hasher.slots) {
		hasher.slots <- struct{}{}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	// With every slot taken, a cancelled call gives up instead of hashing.
	if _, err := hasher.Verify(ctx, "correct horse", ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}
