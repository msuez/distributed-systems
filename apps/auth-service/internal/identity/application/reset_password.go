package application

import (
	"context"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// ResetPasswordInput is a rescue token and the password to set with it. It is only fingerprinted.
type ResetPasswordInput struct {
	Token    string
	Password string
}

// ResetPassword sets a new password for the holder of a rescue token.
type ResetPassword struct {
	Tokens      RescueTokenRedeemer
	Users       PasswordChanger
	Requests    RecoveryCanceller
	Hasher      Hasher
	Idempotency Idempotency
}

// Execute resets the password once per key and reports whether the result is a stored one.
func (r ResetPassword) Execute(ctx context.Context, key string, in ResetPasswordInput) (replayed bool, err error) {
	if err := domain.CheckPassword(in.Password); err != nil {
		return false, err
	}
	tokenHash := domain.HashRescueToken(in.Token)
	// Hashing is slow on purpose: a token that does not work must not cost one.
	usable, err := r.Tokens.Usable(ctx, tokenHash)
	if err != nil {
		return false, err
	}
	var passwordHash string
	if usable {
		if passwordHash, err = r.Hasher.Hash(ctx, in.Password); err != nil {
			return false, err
		}
	}
	call := KeyedCall{Method: "reset-password", Key: key, Request: in}
	// A token that does not work still goes through Once: a repeat of the call that used it gets
	// the stored success.
	return r.Idempotency.Once(ctx, call, &struct{}{}, func(ctx context.Context) error {
		if !usable {
			return domain.ErrRescueTokenInvalid
		}
		userID, err := r.Tokens.Redeem(ctx, tokenHash)
		if err != nil {
			return err
		}
		if err := r.Users.ChangePassword(ctx, userID, passwordHash); err != nil {
			return err
		}
		return r.Requests.Cancel(ctx, userID)
	})
}
