package telemetry

import (
	"context"
	"fmt"
	"log/slog"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/trace"
)

func isBuiltin(h slog.Handler) bool { return fmt.Sprintf("%T", h) == "*slog.defaultHandler" }

// startLogs makes the default logger add the trace to each line of standard output and, with an
// endpoint, export the same records.
func startLogs(ctx context.Context, stdout slog.Handler) (stopper, error) {
	handler := fanout{stdout: stdout}
	var stop stopper
	if enabled("LOGS") {
		res, err := describe(ctx)
		if err != nil {
			return nil, err
		}
		exporter, err := otlploghttp.New(ctx)
		if err != nil {
			return nil, err
		}
		provider := sdklog.NewLoggerProvider(
			sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)), sdklog.WithResource(res))
		handler.export = otelslog.NewHandler("slog", otelslog.WithLoggerProvider(provider))
		stop = provider.Shutdown
	}
	slog.SetDefault(slog.New(handler))
	return stop, nil
}

// fanout writes every record that standard output takes to both.
type fanout struct{ stdout, export slog.Handler }

func (f fanout) Enabled(ctx context.Context, level slog.Level) bool {
	return f.stdout.Enabled(ctx, level)
}

func (f fanout) Handle(ctx context.Context, record slog.Record) error {
	line := record
	if span := trace.SpanContextFromContext(ctx); span.IsValid() {
		line = record.Clone()
		line.AddAttrs(slog.String("trace_id", span.TraceID().String()), slog.String("span_id", span.SpanID().String()))
	}
	// First, and whatever becomes of the export.
	err := f.stdout.Handle(ctx, line)
	if f.export != nil {
		// The SDK takes the trace from ctx itself.
		_ = f.export.Handle(ctx, record)
	}
	return err
}

func (f fanout) WithAttrs(attrs []slog.Attr) slog.Handler {
	f.stdout = f.stdout.WithAttrs(attrs)
	if f.export != nil {
		f.export = f.export.WithAttrs(attrs)
	}
	return f
}

func (f fanout) WithGroup(name string) slog.Handler {
	f.stdout = f.stdout.WithGroup(name)
	if f.export != nil {
		f.export = f.export.WithGroup(name)
	}
	return f
}
