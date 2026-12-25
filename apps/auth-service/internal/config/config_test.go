package config_test

import (
	"strings"
	"testing"
	"time"

	"distributed-systems/apps/auth-service/internal/config"
)

func TestSigningKeyIsRequired(t *testing.T) {
	t.Setenv("AMQP_URL", "amqp://example")
	t.Setenv("KAFKA_BROKERS", "kafka:9092")
	t.Setenv("AUTH_DATABASE_URL", "postgres://example")
	t.Setenv("IDEMPOTENCY_SECRET", "secret")
	t.Setenv("REDIS_URL", "redis://example")
	t.Setenv("JWT_PRIVATE_KEY", "")
	if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "JWT_PRIVATE_KEY") {
		t.Fatalf("got %v", err)
	}
	t.Setenv("JWT_PRIVATE_KEY", "pem")
	if c, err := config.Load(); err != nil || c.JWTPrivateKey != "pem" {
		t.Fatalf("got %v", err)
	}
}

func TestRedisURLIsRequired(t *testing.T) {
	t.Setenv("AMQP_URL", "amqp://example")
	t.Setenv("KAFKA_BROKERS", "kafka:9092")
	t.Setenv("AUTH_DATABASE_URL", "postgres://example")
	t.Setenv("IDEMPOTENCY_SECRET", "secret")
	t.Setenv("JWT_PRIVATE_KEY", "pem")
	t.Setenv("REDIS_URL", "")
	if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "REDIS_URL") {
		t.Fatalf("got %v", err)
	}
	t.Setenv("REDIS_URL", "redis://example")
	if c, err := config.Load(); err != nil || c.RedisURL != "redis://example" {
		t.Fatalf("got %v", err)
	}
}

func required(t *testing.T) {
	t.Helper()
	for _, name := range []string{"AUTH_DATABASE_URL", "IDEMPOTENCY_SECRET", "JWT_PRIVATE_KEY", "REDIS_URL", "AMQP_URL", "KAFKA_BROKERS"} {
		t.Setenv(name, "value")
	}
}

func TestAMQPURLIsRequired(t *testing.T) {
	required(t)
	t.Setenv("AMQP_URL", "")
	if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "AMQP_URL") {
		t.Fatalf("got %v", err)
	}
	t.Setenv("AMQP_URL", "amqp://example")
	if c, err := config.Load(); err != nil || c.AMQPURL != "amqp://example" {
		t.Fatalf("got %v", err)
	}
}

func TestKafkaBrokersAreRequired(t *testing.T) {
	required(t)
	t.Setenv("KAFKA_BROKERS", "")
	if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "KAFKA_BROKERS") {
		t.Fatalf("got %v", err)
	}
	t.Setenv("KAFKA_BROKERS", "kafka:9092")
	if c, err := config.Load(); err != nil || c.KafkaBrokers != "kafka:9092" {
		t.Fatalf("got %v", err)
	}
}

func TestSignupDeadline(t *testing.T) {
	required(t)
	for value, want := range map[string]time.Duration{"": time.Minute, "5s": 5 * time.Second} {
		t.Setenv("SIGNUP_DEADLINE", value)
		if c, err := config.Load(); err != nil || c.SignupDeadline != want {
			t.Errorf("%q: got %v, %v", value, c.SignupDeadline, err)
		}
	}
	for _, value := range []string{"soon", "60", "0s", "-1s"} {
		t.Setenv("SIGNUP_DEADLINE", value)
		if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "SIGNUP_DEADLINE") {
			t.Errorf("%q: got %v", value, err)
		}
	}
}
