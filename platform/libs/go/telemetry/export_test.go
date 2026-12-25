package telemetry_test

import (
	"context"
	"encoding/hex"
	"log/slog"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"

	"distributed-systems/platform/libs/go/telemetry/telemetrytest"
)

func TestEverySignalReachesItsEndpoint(t *testing.T) {
	unset(t)
	out := stdout(t)
	collector := telemetrytest.NewCollector(t)
	t.Setenv("OTEL_SERVICE_NAME", "tested-service")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", collector.URL)
	t.Setenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", collector.URL+"/v1/logs")
	shutdown := start(t)
	ctx, span := otel.Tracer("test").Start(t.Context(), "work")
	counter, err := otel.Meter("test").Int64Counter("ds.test")
	if err != nil {
		t.Fatal(err)
	}
	counter.Add(ctx, 1)
	slog.InfoContext(ctx, "handled", "a", 1)
	slog.DebugContext(ctx, "below the level of standard output")
	span.End()
	shutdown(context.Background())

	traceID := span.SpanContext().TraceID().String()
	for name, text := range map[string]string{
		"traces": collector.Traces(), "metrics": collector.Metrics(), "logs": collector.Logs(),
	} {
		for _, want := range []string{"tested-service", "deployment.environment.name", "local"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s lack %s: %s", name, want, text)
			}
		}
	}
	if !strings.Contains(collector.Traces(), "work") || !strings.Contains(collector.Metrics(), "ds.test") {
		t.Error("span or metric missing")
	}
	records := collector.LogRecords()
	if len(records) != 1 || records[0].GetBody().GetStringValue() != "handled" ||
		hex.EncodeToString(records[0].GetTraceId()) != traceID {
		t.Errorf("records %v", records)
	}
	if !strings.Contains(out.String(), traceID) {
		t.Errorf("standard output lacks the trace: %s", out.String())
	}
}
