//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/auth-service/internal/config"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	notificationv1 "distributed-systems/platform/libs/go/gen/notification/v1"
	"distributed-systems/platform/libs/go/messaging"
	"distributed-systems/platform/libs/go/telemetry"
	"distributed-systems/platform/libs/go/telemetry/telemetrytest"
)

type output struct {
	mu sync.Mutex
	bytes.Buffer
}

func (o *output) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.Buffer.Write(p)
}

func keyed(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "idempotency-key", uuid.NewString())
}

func wantCode(t *testing.T, err error, want codes.Code) {
	t.Helper()
	if status.Code(err) != want {
		t.Fatalf("got %v, want %v", err, want)
	}
}

// A sign-up is followed through every component, and nothing about the person is in what is
// exported or printed, whether the calls succeed or fail.
func TestASignupIsOneTraceAndTelemetryHoldsNothingPersonal(t *testing.T) {
	printed := &output{}
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	slog.SetDefault(slog.New(slog.NewJSONHandler(printed, nil)))
	collector := telemetrytest.NewCollector(t)
	t.Setenv("OTEL_SERVICE_NAME", "auth-service")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)
	// The gauges are read while the service runs, long before the default interval of a minute.
	t.Setenv("OTEL_METRIC_EXPORT_INTERVAL", "200")
	shutdown, err := telemetry.Start(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	brokers := os.Getenv("KAFKA_BROKERS")
	cfg := config.Config{
		DatabaseURL: ownDatabase(t), IdempotencySecret: "test-secret", JWTPrivateKey: signingKey(t),
		RedisURL: os.Getenv("REDIS_URL"), AMQPURL: os.Getenv("AMQP_URL"), SignupDeadline: time.Minute,
		KafkaBrokers: brokers, GRPCAddr: freeAddr(t), HTTPAddr: freeAddr(t),
	}
	stop := start(t, cfg)
	stopped := sync.OnceFunc(stop)
	t.Cleanup(stopped)
	conn, err := grpc.NewClient(cfg.GRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.WaitForReady(true)))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	api := authv1.NewAuthServiceClient(conn)
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()

	var (
		name     = "Zyxwvu " + uuid.NewString()[:8]
		email    = "zyx" + uuid.NewString()[:8] + "@example.com"
		password = "first-secret-passphrase"
		renewed  = "second-secret-passphrase"
		traceID  = hex.EncodeToString(bytes.Repeat([]byte{0x5a}, 16))
		guessed  = strings.Repeat("g", 43)
	)
	signup := &authv1.SignupRequest{Name: name, Email: email, Password: password}
	traced := metadata.AppendToOutgoingContext(keyed(ctx), "traceparent", "00-"+traceID+"-00000000000000cd-01")
	created, err := api.Signup(traced, signup)
	wantCode(t, err, codes.OK)
	userID := created.GetUserId()

	// Stands in for notification-service, which answers within the trace of the command.
	var create notificationv1.CreateContactRequest
	headers := takeCommand(t, cfg.AMQPURL, "notification:create-contact", func(body []byte) bool {
		return proto.Unmarshal(body, &create) == nil && create.GetUserId() == userID
	})
	peer, err := messaging.Connect(cfg.AMQPURL, "notification")
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	traceparent, _ := headers["traceparent"].(string)
	replying := propagation.TraceContext{}.Extract(ctx, propagation.MapCarrier{"traceparent": traceparent})
	if err := peer.AsyncRequest(replying, "auth:contact-created",
		&authv1.ContactCreatedRequest{UserId: userID}, uuid.Nil); err != nil {
		t.Fatal(err)
	}
	// A reply that fails, carrying something personal in its body.
	if err := peer.AsyncRequest(ctx, "auth:contact-created",
		&authv1.ContactCreatedRequest{UserId: email}, uuid.Nil); err != nil {
		t.Fatal(err)
	}
	for {
		got, err := api.GetUser(ctx, &authv1.GetUserRequest{UserId: userID})
		wantCode(t, err, codes.OK)
		if got.GetUser().GetStatus() == authv1.UserStatus_USER_STATUS_ACTIVE {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	awaitRegistration(t, brokers, userID)

	_, err = api.Signup(keyed(ctx), signup)
	wantCode(t, err, codes.AlreadyExists)
	_, err = api.Signup(keyed(ctx), &authv1.SignupRequest{Name: name, Email: "not-an-email-" + name, Password: password})
	wantCode(t, err, codes.InvalidArgument)
	_, err = api.Signin(keyed(ctx), &authv1.SigninRequest{Email: email, Password: "wrong-" + password})
	wantCode(t, err, codes.Unauthenticated)
	session, err := api.Signin(keyed(ctx), &authv1.SigninRequest{Email: email, Password: password})
	wantCode(t, err, codes.OK)
	_, err = api.RequestRecovery(keyed(ctx), &authv1.RequestRecoveryRequest{Email: email})
	wantCode(t, err, codes.OK)
	var recovery notificationv1.SendRecoveryRequest
	takeCommand(t, cfg.AMQPURL, "notification:send-recovery", func(body []byte) bool {
		return proto.Unmarshal(body, &recovery) == nil && recovery.GetUserId() == userID
	})
	_, err = api.ResetPassword(keyed(ctx), &authv1.ResetPasswordRequest{RescueToken: guessed, NewPassword: renewed})
	wantCode(t, err, codes.NotFound)
	_, err = api.ResetPassword(keyed(ctx),
		&authv1.ResetPasswordRequest{RescueToken: recovery.GetRescueToken(), NewPassword: renewed})
	wantCode(t, err, codes.OK)

	stopped()
	shutdown(context.Background())

	inTrace, alone, failed := map[string]bool{}, false, false
	for _, span := range collector.Spans() {
		if hex.EncodeToString(span.GetTraceId()) == traceID {
			inTrace[span.GetName()] = true
		}
		if span.GetName() == "publish notification:send-recovery" {
			alone = len(span.GetParentSpanId()) == 0
		}
		if span.GetName() == "process auth:contact-created" && span.GetStatus().GetMessage() != "" {
			failed = true
		}
	}
	for _, want := range []string{
		"auth.v1.AuthService/Signup", "INSERT", "publish notification:create-contact",
		"process auth:contact-created", "publish identity.user.registered.v1",
	} {
		if !inTrace[want] {
			t.Errorf("the trace of the sign-up lacks %q: %v", want, inTrace)
		}
	}
	if !alone {
		t.Error("the recovery worker did not start a trace of its own")
	}
	if !failed {
		t.Error("the reply that cannot be handled was not exercised")
	}
	metrics := collector.Metrics()
	for _, want := range []string{
		"ds.messages.processed", "ds.message.duration", "ds.outbox.depth", "ds.outbox.age", "ds.cache.requests", "rpc.server.",
	} {
		if !strings.Contains(metrics, want) {
			t.Errorf("metric %s was not exported", want)
		}
	}
	if len(collector.LogRecords()) == 0 || !strings.Contains(printed.String(), traceID) {
		t.Error("logs are missing or lack the trace")
	}
	personal := map[string]string{
		"name": name, "email": email, "password": password, "new password": renewed,
		"access token": session.GetAccessToken(), "rescue token": recovery.GetRescueToken(), "guessed token": guessed,
	}
	everywhere := map[string]string{
		"traces": collector.Traces(), "metrics": metrics, "logs": collector.Logs(), "output": printed.String(),
	}
	for where, text := range everywhere {
		for what, value := range personal {
			if value == "" || strings.Contains(text, value) {
				t.Errorf("the %s is in the %s", what, where)
			}
		}
		// The id is a parameter of the statements and part of the cache keys.
		if strings.Contains(text, userID) {
			t.Errorf("the user id is in the %s", where)
		}
	}
}
