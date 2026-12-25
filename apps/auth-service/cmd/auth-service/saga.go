package main

import (
	"context"
	"time"

	"golang.org/x/sync/errgroup"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/identity/presentation"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
	"distributed-systems/platform/libs/go/messaging"
)

const sweepInterval = time.Second

// runSaga starts the asynchronous side of signup: the replies, the relays of commands and events,
// the sweeper of unanswered registrations and the cleanup of the inbox.
func runSaga(ctx context.Context, g *errgroup.Group, db *postgres.DB, broker *messaging.Client,
	publisher infrastructure.Publisher, listings application.Listings,
) {
	users, sagas := infrastructure.Users{DB: db}, infrastructure.Sagas{DB: db}
	inbox, outbox := infrastructure.Inbox{DB: db}, infrastructure.Outbox{DB: db}
	replies := presentation.Replies{
		Completion: application.CompleteSignup{
			Tx: db, Inbox: inbox, Sagas: sagas, Users: users, Listings: listings,
			Events: infrastructure.EventOutbox{DB: db},
		},
		Rejection: application.RejectSignup{Tx: db, Inbox: inbox, Sagas: sagas, Users: users, Commands: outbox},
	}
	expiry := application.ExpireSignups{Tx: db, Sagas: sagas, Users: users, Commands: outbox}
	g.Go(func() error { return broker.Consume(ctx, replies.Handlers()) })
	g.Go(func() error { return infrastructure.Relay{DB: db, Requester: broker}.Run(ctx) })
	g.Go(func() error { return infrastructure.EventRelay{DB: db, Publisher: publisher}.Run(ctx) })
	g.Go(func() error { return every(ctx, sweepInterval, "expire signups", expiry.Execute) })
	g.Go(func() error { return every(ctx, keyCleanupInterval, "remove old messages", inbox.RemoveOld) })
}
