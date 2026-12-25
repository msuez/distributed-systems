// Package config reads the environment once at startup.
package config

import (
	"fmt"
	"os"
)

// Config is the runtime configuration.
type Config struct {
	DatabaseURL       string
	IdempotencySecret string
	JWTPrivateKey     string
	RedisURL          string
	GRPCAddr          string
	HTTPAddr          string
}

// Load fails when a required variable is missing.
func Load() (Config, error) {
	c := Config{
		DatabaseURL:       os.Getenv("AUTH_DATABASE_URL"),
		IdempotencySecret: os.Getenv("IDEMPOTENCY_SECRET"),
		JWTPrivateKey:     os.Getenv("JWT_PRIVATE_KEY"),
		RedisURL:          os.Getenv("REDIS_URL"),
		GRPCAddr:          valueOr("GRPC_ADDR", ":50051"),
		HTTPAddr:          valueOr("HTTP_ADDR", ":8081"),
	}
	for name, value := range map[string]string{
		"AUTH_DATABASE_URL": c.DatabaseURL, "IDEMPOTENCY_SECRET": c.IdempotencySecret,
		"JWT_PRIVATE_KEY": c.JWTPrivateKey, "REDIS_URL": c.RedisURL,
	} {
		if value == "" {
			return Config{}, fmt.Errorf("%s is required", name)
		}
	}
	return c, nil
}

func valueOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
