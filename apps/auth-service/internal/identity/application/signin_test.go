package application_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
)

const password = "correct horse"

// accounts stands in for the database, which unit tests do not run.
type accounts struct {
	user domain.User
	err  error
}

func (a accounts) FindByEmail(_ context.Context, email string) (domain.User, error) {
	if a.err == nil && email != a.user.Email {
		return domain.User{}, domain.ErrUserNotFound
	}
	return a.user, a.err
}

func (a accounts) FindByID(_ context.Context, id uuid.UUID) (domain.User, error) {
	if a.err == nil && id != a.user.ID {
		return domain.User{}, domain.ErrUserNotFound
	}
	return a.user, a.err
}

// countingVerifier runs the real Argon2 and records how much work was asked for.
type countingVerifier struct {
	infrastructure.Argon2
	calls int
}

func (c *countingVerifier) Verify(ctx context.Context, password, hash string) (bool, error) {
	c.calls++
	return c.Argon2.Verify(ctx, password, hash)
}

type issuer struct{}

func (issuer) Issue(id uuid.UUID, version int32) (application.AccessToken, error) {
	return application.AccessToken{Value: id.String() + "/" + strconv.Itoa(int(version))}, nil
}

func ada(t *testing.T, status domain.Status) domain.User {
	t.Helper()
	hash, err := infrastructure.NewArgon2().Hash(t.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	return domain.User{
		ID: uuid.New(), Email: "ada@example.com", PasswordHash: hash, Status: status, SessionVersion: 3,
	}
}

func TestSigninIssuesATokenForTheNormalizedEmail(t *testing.T) {
	user := ada(t, domain.StatusActive)
	signin := application.Signin{Users: accounts{user: user}, Passwords: infrastructure.NewArgon2(), Tokens: issuer{}}
	token, err := signin.Execute(t.Context(), application.SigninInput{Email: "  ADA@Example.com ", Password: password})
	if err != nil || token.Value != user.ID.String()+"/3" {
		t.Fatalf("got %q, %v", token.Value, err)
	}
}

func TestSigninRefusesEveryBadCredentialAlike(t *testing.T) {
	long := strings.Repeat("a", 129)
	for name, c := range map[string]struct {
		status          domain.Status
		email, password string
		verifications   int
	}{
		"unknown email":   {domain.StatusActive, "bob@example.com", password, 1},
		"malformed email": {domain.StatusActive, "not an email", password, 1},
		"wrong password":  {domain.StatusActive, "ada@example.com", "wrong horse!", 1},
		"pending user":    {domain.StatusPending, "ada@example.com", password, 1},
		// Refused before the account is looked at, so it reveals nothing about it.
		"over-long password": {domain.StatusActive, "ada@example.com", long, 0},
	} {
		verifier := &countingVerifier{Argon2: infrastructure.NewArgon2()}
		signin := application.Signin{Users: accounts{user: ada(t, c.status)}, Passwords: verifier, Tokens: issuer{}}
		token, err := signin.Execute(t.Context(), application.SigninInput{Email: c.email, Password: c.password})
		if !errors.Is(err, domain.ErrUnauthenticated) || token.Value != "" {
			t.Errorf("%s: got %q, %v", name, token.Value, err)
		}
		if verifier.calls != c.verifications {
			t.Errorf("%s: %d verifications, want %d", name, verifier.calls, c.verifications)
		}
	}
}

func TestSigninReportsAnOutageAsSuch(t *testing.T) {
	signin := application.Signin{
		Users: accounts{err: application.ErrUnavailable}, Passwords: infrastructure.NewArgon2(), Tokens: issuer{},
	}
	_, err := signin.Execute(t.Context(), application.SigninInput{Email: "ada@example.com", Password: password})
	if !errors.Is(err, application.ErrUnavailable) || errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatalf("got %v", err)
	}
}
