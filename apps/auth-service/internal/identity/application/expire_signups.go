package application

import (
	"context"
	"errors"
)

// ExpireSignups compensates the registrations that got no answer in time.
type ExpireSignups struct {
	Tx       Transactor
	Sagas    Sagas
	Users    Registrations
	Commands Commands
}

const expiryBatch = 100

// Execute compensates every overdue registration, each in its own transaction. It stops after a
// batch with a failure, and the next run finds what is left.
func (e ExpireSignups) Execute(ctx context.Context) error {
	for {
		overdue, err := e.Sagas.Overdue(ctx, expiryBatch)
		if err != nil {
			return err
		}
		var failures []error
		for _, id := range overdue {
			failures = append(failures, e.Tx.InTx(ctx, func(ctx context.Context) error {
				return compensate(ctx, e.Sagas, e.Users, e.Commands, id)
			}))
		}
		if err := errors.Join(failures...); err != nil || len(overdue) < expiryBatch {
			return err
		}
	}
}
