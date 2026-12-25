//go:build integration

package main

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/auth-service/internal/config"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	notificationv1 "distributed-systems/platform/libs/go/gen/notification/v1"
)

type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// takeRecovery waits for the command about a user and removes it, leaving the others.
func takeRecovery(t *testing.T, url, userID string) string {
	t.Helper()
	conn, err := amqp.Dial(url)
	if err != nil {
		t.Fatal("cannot reach RabbitMQ:", err)
	}
	defer func() { _ = conn.Close() }()
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); {
		delivery, ok, err := ch.Get("notification.commands", false)
		if err != nil {
			if ch, err = conn.Channel(); err != nil {
				t.Fatal(err)
			}
		}
		if !ok {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		var command notificationv1.SendRecoveryRequest
		if delivery.Type == "notification:send-recovery" && proto.Unmarshal(delivery.Body, &command) == nil &&
			command.GetUserId() == userID {
			if err := delivery.Ack(false); err != nil {
				t.Fatal(err)
			}
			return command.GetRescueToken()
		}
	}
	t.Fatal("the send-recovery command was not sent")
	return ""
}

func TestServiceRecoversAPassword(t *testing.T) {
	logs, previous := &safeBuffer{}, slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	cfg := config.Config{
		DatabaseURL: ownDatabase(t), IdempotencySecret: "test-secret", JWTPrivateKey: signingKey(t),
		RedisURL: os.Getenv("REDIS_URL"), AMQPURL: os.Getenv("AMQP_URL"), SignupDeadline: time.Minute,
		KafkaBrokers: "127.0.0.1:1", GRPCAddr: freeAddr(t), HTTPAddr: freeAddr(t),
	}
	t.Cleanup(start(t, cfg))
	conn, err := grpc.NewClient(cfg.GRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	api := authv1.NewAuthServiceClient(conn)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	key := func() context.Context {
		return metadata.AppendToOutgoingContext(ctx, "idempotency-key", uuid.NewString())
	}
	email := uuid.NewString() + "@example.com"
	const password, changed = "correct horse", "battery staple 9"
	created, err := api.Signup(key(), &authv1.SignupRequest{Name: "Ada", Email: email, Password: password}, grpc.WaitForReady(true))
	if err != nil {
		t.Fatal(err)
	}
	takeCreateContact(t, cfg.AMQPURL, created.GetUserId())
	db, err := postgres.Open(cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	// Activation is covered elsewhere.
	if err := db.From(ctx).Exec("UPDATE users SET status = 'active' WHERE id = ?", created.GetUserId()).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := api.RequestRecovery(key(), &authv1.RequestRecoveryRequest{Email: email}); err != nil {
		t.Fatal(err)
	}
	token := takeRecovery(t, cfg.AMQPURL, created.GetUserId())
	if _, err := api.ResetPassword(key(), &authv1.ResetPasswordRequest{RescueToken: token, NewPassword: changed}); err != nil {
		t.Fatal(err)
	}
	if _, err := api.Signin(ctx, &authv1.SigninRequest{Email: email, Password: changed}); err != nil {
		t.Error("cannot sign in with the new password:", err)
	}
	for name, secret := range map[string]string{"token": token, "email": email, "password": changed} {
		if strings.Contains(logs.String(), secret) {
			t.Errorf("the %s was logged", name)
		}
	}
}
