package application

import (
	"context"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// SendRecovery sends the link of one queued request.
type SendRecovery struct {
	Tx     Transactor
	Queue  RecoveryQueue
	Tokens RescueTokenIssuer
	Mailer RecoveryMailer
}

// Execute handles the oldest request and reports whether there was one. It is one transaction:
// when the link cannot be handed over, the request stays and no token is stored.
func (s SendRecovery) Execute(ctx context.Context) (found bool, err error) {
	err = s.Tx.InTx(ctx, func(ctx context.Context) error {
		request, ok, err := s.Queue.Take(ctx)
		if err != nil || !ok {
			return err
		}
		found = true
		if !request.Due {
			return nil
		}
		token := domain.NewRescueToken()
		expiresAt, err := s.Tokens.Issue(ctx, request.UserID, domain.HashRescueToken(token), domain.RescueTokenLifetime)
		if err != nil {
			return err
		}
		// Last, so nothing that can fail comes after the link left.
		return s.Mailer.SendRecovery(ctx, request.UserID, token, expiresAt)
	})
	if err != nil {
		return false, err
	}
	return found, nil
}
