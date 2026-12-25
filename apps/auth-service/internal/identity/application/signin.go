package application

import (
	"context"
	"errors"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// SigninInput is a pair of credentials.
type SigninInput struct {
	Email    string
	Password string
}

// Signin exchanges credentials for an access token.
type Signin struct {
	Users     Accounts
	Passwords PasswordVerifier
	Tokens    TokenIssuer
}

// Execute returns domain.ErrUnauthenticated for any credentials it does not accept.
func (s Signin) Execute(ctx context.Context, in SigninInput) (AccessToken, error) {
	if domain.ExceedsPasswordLimit(in.Password) {
		return AccessToken{}, domain.ErrUnauthenticated
	}
	user, err := s.find(ctx, in.Email)
	if err != nil {
		return AccessToken{}, err
	}
	// An account that was not found has no hash, and still costs a verification: the response
	// time must not tell which emails exist.
	matches, err := s.Passwords.Verify(ctx, in.Password, user.PasswordHash)
	if err != nil {
		return AccessToken{}, err
	}
	if !matches || user.Status != domain.StatusActive {
		return AccessToken{}, domain.ErrUnauthenticated
	}
	return s.Tokens.Issue(user.ID, user.SessionVersion)
}

// find returns the zero user when no account matches the email.
func (s Signin) find(ctx context.Context, email string) (domain.User, error) {
	email, err := domain.NormalizeEmail(email)
	if err != nil {
		return domain.User{}, nil
	}
	user, err := s.Users.FindByEmail(ctx, email)
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.User{}, nil
	}
	return user, err
}
