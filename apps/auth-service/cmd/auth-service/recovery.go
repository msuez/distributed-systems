package main

import (
	"context"

	"golang.org/x/sync/errgroup"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

// recoveryUseCases returns what the two password recovery calls run.
func recoveryUseCases(db *postgres.DB, keys application.Idempotency, hasher application.Hasher,
) (application.RequestRecovery, application.ResetPassword) {
	requests := infrastructure.RecoveryRequests{DB: db}
	return application.RequestRecovery{Requests: requests, Idempotency: keys},
		application.ResetPassword{
			Tokens: infrastructure.RescueTokens{DB: db}, Users: infrastructure.Users{DB: db},
			Requests: requests, Hasher: hasher, Idempotency: keys,
		}
}

// runRecovery starts the worker that sends the queued links, and the cleanup of expired tokens.
func runRecovery(ctx context.Context, g *errgroup.Group, db *postgres.DB, broker infrastructure.Requester) {
	requests, tokens := infrastructure.RecoveryRequests{DB: db}, infrastructure.RescueTokens{DB: db}
	send := application.SendRecovery{
		Tx: db, Queue: requests, Tokens: tokens, Mailer: infrastructure.RecoverySender{Requester: broker},
	}
	g.Go(func() error { return infrastructure.RecoveryWorker{Send: send.Execute}.Run(ctx) })
	g.Go(func() error {
		return every(ctx, keyCleanupInterval, "remove expired rescue tokens", tokens.RemoveExpired)
	})
}
