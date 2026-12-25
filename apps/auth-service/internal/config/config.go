// Package config reads the environment once at startup.
package config

import (
	"fmt"
	"os"
	"time"
)

// Config is the runtime configuration.
type Config struct {
	DatabaseURL       string
	IdempotencySecret string
	JWTPrivateKey     string
	RedisURL          string
	AMQPURL           string
	KafkaBrokers      string
	SignupDeadline    time.Duration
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
		AMQPURL:           os.Getenv("AMQP_URL"),
		KafkaBrokers:      os.Getenv("KAFKA_BROKERS"),
		GRPCAddr:          valueOr("GRPC_ADDR", ":50051"),
		HTTPAddr:          valueOr("HTTP_ADDR", ":8081"),
	}
	for name, value := range map[string]string{
		"AUTH_DATABASE_URL": c.DatabaseURL, "IDEMPOTENCY_SECRET": c.IdempotencySecret,
		"JWT_PRIVATE_KEY": c.JWTPrivateKey, "REDIS_URL": c.RedisURL, "AMQP_URL": c.AMQPURL,
		"KAFKA_BROKERS": c.KafkaBrokers,
	} {
		if value == "" {
			return Config{}, fmt.Errorf("%s is required", name)
		}
	}
	deadline, err := time.ParseDuration(valueOr("SIGNUP_DEADLINE", "60s"))
	if err != nil || deadline <= 0 {
		return Config{}, fmt.Errorf("SIGNUP_DEADLINE must be a positive duration such as 60s")
	}
	c.SignupDeadline = deadline
	return c, nil
}

func valueOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
