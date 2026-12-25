// Command logger-sidecar forwards the logs of the application next to it, without secrets.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Standard output carries the application's records, so the sidecar speaks on standard error.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)).With("service", "logger-sidecar"))
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:4318"
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	var err error
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		err = healthcheck(ctx, addr)
	} else {
		err = serve(ctx, addr)
	}
	if err != nil {
		slog.ErrorContext(ctx, "sidecar stopped", "error", err)
		os.Exit(1)
	}
}
