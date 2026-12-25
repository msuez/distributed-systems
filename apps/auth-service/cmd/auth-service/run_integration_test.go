//go:build integration

package main

import (
	"context"
	"net"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	"distributed-systems/apps/auth-service/internal/config"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	"distributed-systems/platform/libs/go/messaging"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	return listener.Addr().String()
}

// start runs the service until the returned stop, which fails the test unless it ends cleanly.
func start(t *testing.T, cfg config.Config) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan error, 1)
	go func() { stopped <- run(ctx, cfg) }()
	return func() {
		cancel()
		select {
		case err := <-stopped:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(15 * time.Second):
			t.Error("the service did not stop")
		}
	}
}

func TestServiceAnnouncesASignupItCompleted(t *testing.T) {
	brokers := os.Getenv("KAFKA_BROKERS")
	userID := completeSignup(t, brokers)
	awaitRegistration(t, brokers, userID)
}

// completeSignup runs the service with these brokers until a sign-up is active, and stops it.
func completeSignup(t *testing.T, brokers string) (userID string) {
	t.Helper()
	cfg := config.Config{
		DatabaseURL: ownDatabase(t), IdempotencySecret: "test-secret", JWTPrivateKey: signingKey(t),
		RedisURL: os.Getenv("REDIS_URL"), AMQPURL: os.Getenv("AMQP_URL"), SignupDeadline: time.Minute,
		KafkaBrokers: brokers,
		GRPCAddr:     freeAddr(t), HTTPAddr: freeAddr(t),
	}
	stop := start(t, cfg)
	// Stopped before returning, which also tells whether the event left in time or has to.
	t.Cleanup(stop)
	conn, err := grpc.NewClient(cfg.GRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	api := authv1.NewAuthServiceClient(conn)
	ctx, cancel := context.WithTimeout(metadata.AppendToOutgoingContext(t.Context(), "idempotency-key", uuid.NewString()),
		20*time.Second)
	defer cancel()
	created, err := api.Signup(ctx, &authv1.SignupRequest{
		Name: "Ada", Email: uuid.NewString() + "@example.com", Password: "correct horse",
	}, grpc.WaitForReady(true))
	if err != nil || created.GetStatus() != authv1.UserStatus_USER_STATUS_PENDING {
		t.Fatalf("got %v, %v", created.GetStatus(), err)
	}
	// The relay sends the command. Taking it also keeps it from piling up in the shared queue.
	takeCreateContact(t, cfg.AMQPURL, created.GetUserId())
	// Stands in for notification-service.
	peer, err := messaging.Connect(cfg.AMQPURL, "notification")
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	reply := &authv1.ContactCreatedRequest{UserId: created.GetUserId()}
	if err := peer.AsyncRequest(ctx, "auth:contact-created", reply, uuid.Nil); err != nil {
		t.Fatal(err)
	}
	for {
		got, err := api.GetUser(ctx, &authv1.GetUserRequest{UserId: created.GetUserId()})
		if err != nil {
			t.Fatal("the user did not become active:", err)
		}
		if got.GetUser().GetStatus() == authv1.UserStatus_USER_STATUS_ACTIVE {
			return created.GetUserId()
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestServiceWorksAndStopsWithoutKafka(t *testing.T) {
	completeSignup(t, "127.0.0.1:1")
}
