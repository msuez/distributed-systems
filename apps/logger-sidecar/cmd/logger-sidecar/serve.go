package main

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"distributed-systems/apps/logger-sidecar/internal/pipeline"
	"distributed-systems/apps/logger-sidecar/internal/receiver"
	"distributed-systems/apps/logger-sidecar/internal/sink"
)

const (
	// Well above what an exporter's batch of a few hundred records takes.
	maxBodyBytes  = 2 << 20
	maxBodyValues = 50_000
	flushTimeout  = 5 * time.Second
	reportEvery   = 10 * time.Second
)

// limits keep the sidecar within its memory limit of 96 MiB. Values are bounded as well as
// bytes: once decoded they take many times their encoded size. A record with ten attributes has
// about twenty.
var limits = pipeline.Limits{
	QueuedRequests: 256, QueuedValues: 200_000, QueuedBytes: 8 << 20, BatchRecords: 512, BatchBytes: maxBodyBytes, Interval: time.Second,
}

// destination is Datadog when there is a key, and standard output otherwise. A mistake here must
// not stop the application's pod from starting, so it falls back instead of failing.
func destination() pipeline.Sink {
	key, url := strings.TrimSpace(os.Getenv("DD_API_KEY")), os.Getenv("DD_LOGS_ENDPOINT")
	if key != "" && url != "" {
		return sink.NewDatadog(url, key)
	}
	if key != "" {
		slog.Warn("DD_LOGS_ENDPOINT is not set, so logs go to standard output")
	}
	return sink.Stdout{W: os.Stdout}
}

// serve receives until ctx ends, and then delivers what is left.
func serve(ctx context.Context, addr string) error {
	buffer := pipeline.New(destination(), limits)
	flushMetrics, err := startMetrics(ctx, buffer.Dropped)
	if err != nil {
		return err
	}
	// After the last delivery, so that what it lost is counted.
	defer flushMetrics(context.WithoutCancel(ctx))
	var lc net.ListenConfig
	listener, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	server := &http.Server{
		Handler:           receiver.Handler(buffer, maxBodyBytes, maxBodyValues),
		ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 5 * time.Second,
		WriteTimeout: 5 * time.Second, IdleTimeout: time.Minute,
	}
	delivering, abort := context.WithCancel(context.WithoutCancel(ctx))
	defer abort()
	delivered := make(chan struct{})
	go func() {
		defer close(delivered)
		buffer.Run(delivering)
	}()
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	reported := map[string]int64{}
	report := func() {
		if dropped := buffer.Dropped(); !maps.Equal(dropped, reported) {
			slog.Warn("logs dropped", "records_by_reason", dropped)
			reported = dropped
		}
	}
	ticker := time.NewTicker(reportEvery)
	defer ticker.Stop()
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
		case <-ticker.C:
			report()
		case err = <-served:
			buffer.Close()
			<-delivered
			return err
		}
	}
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), flushTimeout)
	defer cancel()
	stop := context.AfterFunc(stopCtx, abort)
	defer stop()
	err = server.Shutdown(stopCtx)
	buffer.Close()
	<-delivered
	report()
	if errors.Is(err, context.DeadlineExceeded) {
		return nil
	}
	return err
}
