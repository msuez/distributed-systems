// Command auth-service owns user identity.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"distributed-systems/apps/auth-service/internal/config"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "auth-service"))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	cfg, err := config.Load()
	if err == nil {
		err = run(ctx, cfg)
	}
	if err != nil {
		slog.Error("service stopped", "error", err)
		os.Exit(1)
	}
}
