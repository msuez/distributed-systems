//go:build integration

package postgres_test

import (
	"os"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
	"distributed-systems/platform/libs/go/telemetry/telemetrytest"
)

func TestStatementsAreSpansWithoutTheirParameters(t *testing.T) {
	recording := telemetrytest.Record(t)
	db, err := postgres.Open(os.Getenv("AUTH_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	var out string
	if err := db.From(t.Context()).Raw("SELECT 'outside any trace'").Scan(&out).Error; err != nil {
		t.Fatal(err)
	}
	if n := len(recording.Ended()); n != 0 {
		t.Fatalf("%d spans outside a trace", n)
	}
	ctx, parent := otel.Tracer("test").Start(t.Context(), "request")
	if err := db.From(ctx).Raw("SELECT ?::text", "ada@example.com").Scan(&out).Error; err != nil {
		t.Fatal(err)
	}
	// PostgreSQL quotes the value it cannot read in the message of the error.
	if err := db.From(ctx).Exec("DELETE FROM users WHERE id = ?::uuid", "eve@example.com").Error; err == nil {
		t.Fatal("no error")
	}
	parent.End()
	query := recording.Span(t, "SELECT")
	got := telemetrytest.Attributes(query)
	if query.SpanKind() != trace.SpanKindClient || query.Parent().SpanID() != parent.SpanContext().SpanID() ||
		got["db.system.name"] != "postgresql" || got["db.query.text"] != "SELECT $1::text" {
		t.Errorf("kind %v, attributes %v", query.SpanKind(), got)
	}
	failed := recording.Span(t, "DELETE")
	if failed.Status().Code != codes.Error || failed.Status().Description != "22P02" {
		t.Errorf("status %+v", failed.Status())
	}
	if dump := recording.Dump(t); strings.Contains(dump, "@example.com") {
		t.Errorf("a parameter was recorded: %s", dump)
	}
}
