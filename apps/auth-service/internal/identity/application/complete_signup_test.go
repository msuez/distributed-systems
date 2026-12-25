package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// transaction commits unless fn fails, and then lets the caller go away.
type transaction struct {
	gone      context.CancelFunc
	committed *bool
}

func (tx transaction) InTx(ctx context.Context, fn func(context.Context) error) error {
	err := fn(ctx)
	*tx.committed = err == nil
	tx.gone()
	return err
}

type inbox struct {
	fresh bool
	err   error
}

func (i inbox) Record(context.Context, uuid.UUID) (bool, error) { return i.fresh, i.err }

type completedSagas struct{ application.Sagas }

func (completedSagas) Finish(context.Context, uuid.UUID, domain.SagaStatus) (bool, error) {
	return true, nil
}

type activations struct{ application.Registrations }

func (activations) Activate(context.Context, uuid.UUID) error { return nil }

// listings records whether each expiry came after the commit, with a context still alive.
type listings struct {
	committed bool
	effective []bool
}

func (l *listings) Expire(ctx context.Context) {
	l.effective = append(l.effective, l.committed && ctx.Err() == nil)
}

func TestCompletionExpiresTheListingsAfterTheCommit(t *testing.T) {
	broken := errors.New("database is gone")
	for name, c := range map[string]struct {
		inbox inbox
		want  int
	}{
		"new message": {inbox{fresh: true}, 1},
		// A crash between commit and expiry may have left the first attempt's pages.
		"duplicate": {inbox{}, 1},
		"failed":    {inbox{err: broken}, 0},
	} {
		ctx, cancel := context.WithCancel(t.Context())
		expired := &listings{}
		complete := application.CompleteSignup{
			Tx: transaction{cancel, &expired.committed}, Inbox: c.inbox,
			Sagas: completedSagas{}, Users: activations{}, Listings: expired, Events: &events{},
		}
		err := complete.Execute(ctx, uuid.New(), uuid.NewString())
		if !errors.Is(err, c.inbox.err) || len(expired.effective) != c.want || (c.want == 1 && !expired.effective[0]) {
			t.Errorf("%s: expiries %v, err %v", name, expired.effective, err)
		}
	}
}
