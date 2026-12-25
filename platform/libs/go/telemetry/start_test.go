package telemetry_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"

	"distributed-systems/platform/libs/go/telemetry"
)

// stdout makes the default logger write to the returned buffer, as a service does to its output.
func stdout(t *testing.T) *bytes.Buffer {
	t.Helper()
	var out bytes.Buffer
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	slog.SetDefault(slog.New(slog.NewJSONHandler(&out, nil)).With("service", "test"))
	return &out
}

func unset(t *testing.T) {
	t.Helper()
	for _, name := range []string{"", "TRACES_", "METRICS_", "LOGS_"} {
		t.Setenv("OTEL_EXPORTER_OTLP_"+name+"ENDPOINT", "")
		_ = os.Unsetenv("OTEL_EXPORTER_OTLP_" + name + "ENDPOINT")
	}
}

func start(t *testing.T) func(context.Context) {
	t.Helper()
	shutdown, err := telemetry.Start(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return shutdown
}

func TestWithoutEndpointsNothingIsRecorded(t *testing.T) {
	unset(t)
	stdout(t)
	shutdown := start(t)
	defer shutdown(context.Background())
	_, span := otel.Tracer("test").Start(t.Context(), "work")
	defer span.End()
	if span.IsRecording() {
		t.Error("a span is recorded")
	}
}

func TestStandardOutputCarriesTheTraceOfTheCall(t *testing.T) {
	unset(t)
	out := stdout(t)
	defer start(t)(context.Background())
	ctx := trace.ContextWithSpanContext(t.Context(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{0xab}, SpanID: trace.SpanID{0xcd},
	}))
	slog.With("a", 1).InfoContext(ctx, "handled")
	slog.Info("idle")
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	var first map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatal(err)
	}
	if first["trace_id"] != "ab000000000000000000000000000000" || first["span_id"] != "cd00000000000000" ||
		first["service"] != "test" || first["a"] != float64(1) {
		t.Errorf("got %v", first)
	}
	if strings.Contains(lines[1], "trace_id") {
		t.Errorf("got %s", lines[1])
	}
}

func TestAMissingCollectorDoesNotHoldTheShutdown(t *testing.T) {
	unset(t)
	stdout(t)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://10.255.255.1:4318")
	shutdown := start(t)
	ctx, span := otel.Tracer("test").Start(t.Context(), "work")
	slog.InfoContext(ctx, "handled")
	span.End()
	began := time.Now()
	shutdown(context.Background())
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("shutdown took %s", took)
	}
}
