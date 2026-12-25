package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
)

type events struct {
	registered []uuid.UUID
	err        error
}

func (e *events) UserRegistered(_ context.Context, userID uuid.UUID) error {
	e.registered = append(e.registered, userID)
	return e.err
}

type sagaEnding struct {
	application.Sagas
	changed bool
}

func (s sagaEnding) Finish(context.Context, uuid.UUID, domain.SagaStatus) (bool, error) {
	return s.changed, nil
}

func TestCompletionAnnouncesOnlyARegistrationItChanged(t *testing.T) {
	broken := errors.New("database is gone")
	for name, c := range map[string]struct {
		fresh, changed bool
		err            error
		want           int
	}{
		"saga completed":     {fresh: true, changed: true, want: 1},
		"duplicate reply":    {changed: true},
		"late or losing":     {fresh: true},
		"event not storable": {fresh: true, changed: true, err: broken, want: 1},
	} {
		user, committed := uuid.New(), false
		announced := &events{err: c.err}
		complete := application.CompleteSignup{
			Tx: transaction{func() {}, &committed}, Inbox: inbox{fresh: c.fresh},
			Sagas: sagaEnding{changed: c.changed}, Users: activations{}, Listings: &listings{}, Events: announced,
		}
		err := complete.Execute(t.Context(), uuid.New(), user.String())
		if !errors.Is(err, c.err) || committed != (c.err == nil) {
			t.Errorf("%s: err %v, committed %v", name, err, committed)
		}
		if len(announced.registered) != c.want || (c.want == 1 && announced.registered[0] != user) {
			t.Errorf("%s: announced %v, want %d", name, announced.registered, c.want)
		}
	}
}
