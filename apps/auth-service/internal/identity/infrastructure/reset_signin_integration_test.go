//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
)

// verifyThen runs something after the old password was accepted and before the session is issued.
type verifyThen struct {
	infrastructure.Argon2
	then func()
}

func (v verifyThen) Verify(ctx context.Context, password, hash string) (bool, error) {
	ok, err := v.Argon2.Verify(ctx, password, hash)
	v.then()
	return ok, err
}

type issued struct{ version int32 }

func (i *issued) Issue(_ uuid.UUID, version int32) (application.AccessToken, error) {
	i.version = version
	return application.AccessToken{ExpiresAt: time.Now()}, nil
}

func TestASigninOvertakenByAResetGetsAnOutdatedSession(t *testing.T) {
	db, signup := setup(t)
	user, token := sendLink(t, db, signup)
	session := &issued{}
	signin := application.Signin{
		Users: infrastructure.Users{DB: db}, Tokens: session,
		Passwords: verifyThen{infrastructure.NewArgon2(), func() {
			if err := reset(t, db, token); err != nil {
				t.Error(err)
			}
		}},
	}
	if _, err := signin.Execute(t.Context(), application.SigninInput{Email: user.email, Password: input().Password}); err != nil {
		t.Fatal(err)
	}
	profile := application.GetProfile{Users: infrastructure.Users{DB: db}}
	if _, err := profile.Execute(t.Context(), user.id.String(), session.version); err == nil {
		t.Error("the session of the old password is still accepted")
	}
}

func TestTokenCheckReportsADatabaseOutage(t *testing.T) {
	db, cut := cuttableDB(t)
	cut()
	_, err := infrastructure.RescueTokens{DB: db}.Usable(t.Context(), []byte("hash"))
	if !errors.Is(err, application.ErrUnavailable) {
		t.Errorf("got %v, want ErrUnavailable", err)
	}
}
