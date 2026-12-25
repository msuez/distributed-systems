//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"testing"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
)

// verifications records the stored hash each check ran against.
type verifications struct {
	infrastructure.Argon2
	hashes []string
}

func (v *verifications) Verify(ctx context.Context, password, hash string) (bool, error) {
	v.hashes = append(v.hashes, hash)
	return v.Argon2.Verify(ctx, password, hash)
}

// A rejected email must be indistinguishable from one that never signed up.
func TestSigninAfterRejectionCostsAndAnswersLikeAnUnknownEmail(t *testing.T) {
	db, signup := setup(t)
	in := input()
	id := signUp(t, signup, in)
	if err := rejection(db).Execute(t.Context(), newMessageID(t), id.String()); err != nil {
		t.Fatal(err)
	}
	verifier := &verifications{Argon2: infrastructure.NewArgon2()}
	signin := application.Signin{Users: infrastructure.Users{DB: db}, Passwords: verifier, Tokens: anyToken{}}
	for _, email := range []string{in.Email, input().Email, ""} {
		_, err := signin.Execute(t.Context(), application.SigninInput{Email: email, Password: in.Password})
		if !errors.Is(err, domain.ErrUnauthenticated) {
			t.Errorf("%q: got %v", email, err)
		}
	}
	if len(verifier.hashes) != 3 || verifier.hashes[0] != "" || verifier.hashes[1] != "" || verifier.hashes[2] != "" {
		t.Errorf("verified against %d hashes, want three empty ones", len(verifier.hashes))
	}
}
