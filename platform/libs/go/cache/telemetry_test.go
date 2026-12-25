package cache_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"

	"distributed-systems/platform/libs/go/cache"
	"distributed-systems/platform/libs/go/telemetry/telemetrytest"
)

func TestHitsMissesAndErrorsAreCountedAndCommandsNameNoKey(t *testing.T) {
	recording := telemetrytest.Record(t)
	server := miniredis.RunT(t)
	rdb, err := cache.Open("redis://" + server.Addr())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rdb.Close() })
	values := cache.New[string](rdb, time.Minute).Named("profiles")
	load := func(context.Context) (string, error) { return "secret-value", nil }
	ctx, span := otel.Tracer("test").Start(t.Context(), "request")
	for range 2 {
		if _, err := values.Get(ctx, "user:ada@example.com", load); err != nil {
			t.Fatal(err)
		}
	}
	server.Close()
	if _, err := values.Get(ctx, "user:ada@example.com", load); err != nil {
		t.Fatal(err)
	}
	span.End()
	got := recording.Points(t, "ds.cache.requests")
	for _, outcome := range []string{"hit", "miss", "error"} {
		if got["cache=profiles,outcome="+outcome] != 1 {
			t.Errorf("%s: %v", outcome, got)
		}
	}
	command := recording.Span(t, "GET")
	if command.SpanKind() != trace.SpanKindClient || command.Parent().SpanID() != span.SpanContext().SpanID() ||
		telemetrytest.Attributes(command)["db.system.name"] != "redis" {
		t.Errorf("kind %v, attributes %v", command.SpanKind(), telemetrytest.Attributes(command))
	}
	if dump := recording.Dump(t); strings.Contains(dump, "ada@") || strings.Contains(dump, "secret-value") {
		t.Errorf("a key or value was recorded: %s", dump)
	}
}

func TestCommandsOutsideATraceMakeNoSpan(t *testing.T) {
	recording := telemetrytest.Record(t)
	rdb, err := cache.Open("redis://" + miniredis.RunT(t).Addr())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rdb.Close() })
	rdb.Get(t.Context(), "k")
	if n := len(recording.Ended()); n != 0 {
		t.Errorf("%d spans", n)
	}
}
