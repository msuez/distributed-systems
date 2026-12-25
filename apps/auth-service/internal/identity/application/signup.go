package application

import (
	"context"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// SignupInput is a registration request.
type SignupInput struct {
	Name     string
	Email    string
	Password string
}

// SignupResult is what the caller learns about the new account. It is stored for replays, so its
// JSON names must stay stable.
type SignupResult struct {
	UserID uuid.UUID     `json:"user_id"`
	Status domain.Status `json:"status"`
}

// Signup registers a user.
type Signup struct {
	Users       Users
	Hasher      Hasher
	Idempotency Idempotency
}

// Execute registers the user once per key and reports whether the result is a stored one.
func (s Signup) Execute(ctx context.Context, key string, in SignupInput) (result SignupResult, replayed bool, err error) {
	user, err := domain.NewUser(in.Name, in.Email)
	if err != nil {
		return result, false, err
	}
	if err := domain.CheckPassword(in.Password); err != nil {
		return result, false, err
	}
	// Hashing is slow on purpose, so it stays outside the transaction.
	if user.PasswordHash, err = s.Hasher.Hash(ctx, in.Password); err != nil {
		return result, false, err
	}
	call := KeyedCall{Method: "signup", Key: key, Request: in}
	replayed, err = s.Idempotency.Once(ctx, call, &result, func(ctx context.Context) error {
		result = SignupResult{UserID: user.ID, Status: user.Status}
		return s.Users.Add(ctx, user)
	})
	return result, replayed, err
}
