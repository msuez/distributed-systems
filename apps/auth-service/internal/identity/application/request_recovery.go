package application

import (
	"context"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// RequestRecovery asks for a rescue link to be sent to whoever owns an email.
type RequestRecovery struct {
	Requests    RecoveryRequests
	Idempotency Idempotency
}

// Execute does the same work and gives the same answer whether or not a user has the email. The
// link is sent later, so neither the time taken nor a broker outage tells them apart.
func (r RequestRecovery) Execute(ctx context.Context, key, email string) (replayed bool, err error) {
	normalized, err := domain.NormalizeEmail(email)
	if err != nil {
		return false, err
	}
	call := KeyedCall{Method: "request-recovery", Key: key, Request: email}
	return r.Idempotency.Once(ctx, call, &struct{}{}, func(ctx context.Context) error {
		return r.Requests.Add(ctx, normalized)
	})
}
