// Package application holds one use case per file and the ports they need.
package application

import (
	"context"
	"errors"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

var (
	// ErrKeyReused means an idempotency key came back with a different request.
	ErrKeyReused = errors.New("idempotency key was used for another request")
	// ErrInProgress means the same operation is still running.
	ErrInProgress = errors.New("the same request is still in progress")
	// ErrUnavailable means a dependency cannot answer now and the call may be repeated.
	ErrUnavailable = errors.New("dependency is unavailable")
)

// Users stores accounts.
type Users interface {
	// Add returns domain.ErrEmailTaken when a live account uses the email.
	Add(ctx context.Context, user domain.User) error
}

// Hasher turns a plain password into a storable hash.
type Hasher interface {
	Hash(ctx context.Context, password string) (string, error)
}

// KeyedCall identifies one logical operation.
type KeyedCall struct {
	Method  string
	Key     string
	Request any
}

// Idempotency runs an effect at most once per key.
type Idempotency interface {
	// Once runs effect in a transaction that also stores result. When the key was already used
	// for the same request, it loads the stored result instead and reports replayed.
	Once(ctx context.Context, call KeyedCall, result any, effect func(context.Context) error) (replayed bool, err error)
}
