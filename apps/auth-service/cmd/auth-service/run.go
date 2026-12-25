package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"

	"distributed-systems/apps/auth-service/internal/config"
	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/identity/presentation"
	"distributed-systems/apps/auth-service/internal/platform/grpcserver"
	"distributed-systems/apps/auth-service/internal/platform/ops"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
	"distributed-systems/platform/libs/go/cache"
	"distributed-systems/platform/libs/go/events"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	"distributed-systems/platform/libs/go/messaging"
)

const (
	keyCleanupInterval = time.Hour
	shutdownTimeout    = 10 * time.Second
)

// run wires the service and blocks until ctx ends or a component fails.
func run(ctx context.Context, cfg config.Config) error {
	// The key is loaded first, so a bad one stops the service before it connects anywhere.
	tokens, err := infrastructure.NewTokens(cfg.JWTPrivateKey, time.Now)
	if err != nil {
		return err
	}
	// Redis only speeds up reads, so it is not connected here and is not part of readiness.
	rdb, err := cache.Open(cfg.RedisURL)
	if err != nil {
		return err
	}
	// Runs after every server has stopped.
	defer func() { _ = rdb.Close() }()
	db, err := postgres.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	stopObserving, err := infrastructure.ObserveOutboxes(db)
	if err != nil {
		return err
	}
	// Runs before the database is closed.
	defer stopObserving()
	keys := infrastructure.Idempotency{DB: db, Secret: []byte(cfg.IdempotencySecret)}
	// One hasher for sign-up and sign-in, so both share its concurrency limit.
	users, passwords := infrastructure.Users{DB: db}, infrastructure.NewArgon2()
	directory := infrastructure.NewCachedDirectory(infrastructure.Directory{DB: db}, rdb)
	broker, err := messaging.Connect(cfg.AMQPURL, "auth")
	if err != nil {
		return err
	}
	defer broker.Close()
	// Events go to Kafka, which like RabbitMQ may be away: it is not part of readiness.
	publisher, err := events.Connect(cfg.KafkaBrokers)
	if err != nil {
		return err
	}
	defer publisher.Close()
	signups := application.Signup{
		Users: users, Hasher: passwords, Idempotency: keys, Deadline: cfg.SignupDeadline,
		Sagas: infrastructure.Sagas{DB: db}, Commands: infrastructure.Outbox{DB: db},
	}
	grpcServer := grpcserver.New()
	server := presentation.Server{
		Signups:        signups,
		Authentication: application.Signin{Users: users, Passwords: passwords, Tokens: tokens},
		Profiles:       application.GetProfile{Users: users},
		Listing:        application.ListUsers{Directory: directory},
		Lookup:         application.GetUser{Directory: directory},
	}
	server.Recovery, server.Reset = recoveryUseCases(db, keys, passwords)
	authv1.RegisterAuthServiceServer(grpcServer, server)
	opsServer := ops.NewServer(cfg.HTTPAddr, db.Ping, presentation.JWKSRoute(tokens.JWKS()))

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return serveGRPC(ctx, grpcServer, cfg.GRPCAddr) })
	g.Go(func() error {
		if err := opsServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	g.Go(func() error { return every(ctx, keyCleanupInterval, "remove expired keys", keys.RemoveExpired) })
	runSaga(ctx, g, db, broker, publisher, directory)
	runRecovery(ctx, g, db, broker)
	g.Go(func() error {
		<-ctx.Done()
		stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		// Closing listeners first lets in-flight calls finish; the timeout cuts off stuck ones.
		stopped := context.AfterFunc(stopCtx, grpcServer.Stop)
		defer stopped()
		grpcServer.GracefulStop()
		return opsServer.Shutdown(stopCtx)
	})
	slog.Info("service started", "grpc", cfg.GRPCAddr, "http", cfg.HTTPAddr)
	return g.Wait()
}

func serveGRPC(ctx context.Context, server *grpc.Server, addr string) error {
	var lc net.ListenConfig
	listener, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	return server.Serve(listener)
}

// every repeats task until ctx ends. A failure is logged and tried again at the next tick.
func every(ctx context.Context, interval time.Duration, name string, task func(context.Context) error) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := task(ctx); err != nil {
				slog.ErrorContext(ctx, "background task failed", "task", name, "error", err)
			}
		}
	}
}
