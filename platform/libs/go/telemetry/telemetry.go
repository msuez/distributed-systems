// Package telemetry sends traces, metrics and logs over OTLP/HTTP when the standard OTEL_*
// environment variables say where. Without them nothing is recorded or sent.
package telemetry

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"slices"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

// flushTimeout bounds how long a shutdown waits for a collector.
const flushTimeout = 2 * time.Second

type stopper func(context.Context) error

// Start turns on every signal that has an endpoint, and adds trace_id and span_id to what the
// default logger writes. Call it once, after setting that logger. The returned function flushes
// what is left; it is bounded and reports its failures itself.
func Start(ctx context.Context) (shutdown func(context.Context), err error) {
	// Wrapping the built-in handler would make it call itself, so it is replaced.
	base := slog.Default().Handler()
	if isBuiltin(base) {
		base = slog.NewJSONHandler(os.Stdout, nil)
	}
	quiet := slog.New(base)
	// The SDK reports here, never over OTLP, where a failure would cause the next one.
	otel.SetErrorHandler(newErrorHandler(quiet))
	otel.SetTextMapPropagator(propagation.TraceContext{})
	return start(ctx, quiet,
		func(ctx context.Context) (stopper, error) { return startTraces(ctx) },
		func(ctx context.Context) (stopper, error) { return startMetrics(ctx) },
		func(ctx context.Context) (stopper, error) { return startLogs(ctx, base) },
	)
}

// StartMetrics turns only the metrics on, for a process whose logs must not be exported.
func StartMetrics(ctx context.Context) (shutdown func(context.Context), err error) {
	return start(ctx, slog.Default(), startMetrics)
}

func start(ctx context.Context, log *slog.Logger, signals ...func(context.Context) (stopper, error)) (func(context.Context), error) {
	var stoppers []stopper
	shutdown := func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, flushTimeout)
		defer cancel()
		results := make(chan error, len(stoppers))
		// At once, so that one slow signal does not use up the time of the others.
		for _, stop := range stoppers {
			go func() { results <- stop(ctx) }()
		}
		var failed error
		for range stoppers {
			failed = errors.Join(failed, <-results)
		}
		if failed != nil {
			log.WarnContext(ctx, "telemetry not flushed", "error", failed)
		}
	}
	for _, signal := range signals {
		stop, err := signal(ctx)
		if err != nil {
			shutdown(ctx)
			return func(context.Context) {}, err
		}
		if stop != nil {
			stoppers = append(stoppers, stop)
		}
	}
	return shutdown, nil
}

// enabled reports whether the environment names an endpoint for signal.
func enabled(signal string) bool {
	return slices.ContainsFunc([]string{"", signal + "_"}, func(part string) bool {
		return os.Getenv("OTEL_EXPORTER_OTLP_"+part+"ENDPOINT") != ""
	})
}
