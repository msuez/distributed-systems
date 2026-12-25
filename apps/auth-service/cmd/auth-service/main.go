// Command auth-service owns user identity.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"distributed-systems/apps/auth-service/internal/config"
	"distributed-systems/platform/libs/go/telemetry"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "auth-service"))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	// A service without telemetry is still a service.
	flush, err := telemetry.Start(ctx)
	if err != nil {
		slog.Warn("telemetry is off", "error", err)
	}
	cfg, err := config.Load()
	if err == nil {
		err = run(ctx, cfg)
	}
	if err != nil {
		slog.Error("service stopped", "error", err)
	}
	// Last, so that the shutdown is reported too.
	flush(context.Background())
	if err != nil {
		os.Exit(1)
	}
}
