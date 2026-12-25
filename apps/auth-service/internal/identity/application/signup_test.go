package application_test

import (
	"context"
	"errors"
	"testing"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
)

type addUsers struct{ err error }

func (a addUsers) Add(context.Context, domain.User) error { return a.err }

type hasher struct{}

func (hasher) Hash(context.Context, string) (string, error) { return "hash", nil }

// once runs the effect unless the call is a replay, and then lets the caller go away.
type once struct {
	replay    bool
	gone      context.CancelFunc
	committed *bool
}

func (o once) Once(ctx context.Context, _ application.KeyedCall, _ any, effect func(context.Context) error) (bool, error) {
	defer func() {
		o.gone()
		*o.committed = true
	}()
	if o.replay {
		return true, nil
	}
	return false, effect(ctx)
}

// listings records whether each expiry came after the commit, with a context still alive.
type listings struct {
	committed bool
	effective []bool
}

func (l *listings) Expire(ctx context.Context) {
	l.effective = append(l.effective, l.committed && ctx.Err() == nil)
}

func TestSignupExpiresTheListings(t *testing.T) {
	for name, c := range map[string]struct {
		replay bool
		err    error
		want   int
	}{
		"new user": {want: 1},
		// A crash between commit and expiry may have left the first attempt's pages.
		"replay":  {replay: true, want: 1},
		"refused": {err: domain.ErrEmailTaken, want: 0},
	} {
		ctx, cancel := context.WithCancel(t.Context())
		expired := &listings{}
		signup := application.Signup{
			Users: addUsers{c.err}, Hasher: hasher{}, Listings: expired,
			Idempotency: once{replay: c.replay, gone: cancel, committed: &expired.committed},
		}
		_, _, err := signup.Execute(ctx, "key", application.SignupInput{
			Name: "Ada", Email: "ada@example.com", Password: "correct horse",
		})
		if !errors.Is(err, c.err) || len(expired.effective) != c.want || (c.want == 1 && !expired.effective[0]) {
			t.Errorf("%s: expiries %v, err %v", name, expired.effective, err)
		}
	}
}
