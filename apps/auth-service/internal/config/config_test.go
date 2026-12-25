package config_test

import (
	"strings"
	"testing"

	"distributed-systems/apps/auth-service/internal/config"
)

func TestSigningKeyIsRequired(t *testing.T) {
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
