package ops_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/trace"

	"distributed-systems/apps/auth-service/internal/platform/ops"
	"distributed-systems/platform/libs/go/telemetry/telemetrytest"
)

func TestRoutesAreTracedAndMeasuredAndHealthChecksAreNot(t *testing.T) {
	recording := telemetrytest.Record(t)
	server := ops.NewServer(":0", func(context.Context) error { return nil },
		ops.Route{Path: "/keys", Handler: func(c *gin.Context) { c.Status(http.StatusNoContent) }})
	for _, path := range []string{"/healthz", "/readyz", "/keys?token=hidden", "/nowhere/123"} {
		server.Handler.ServeHTTP(httptest.NewRecorder(),
			httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	}
	if n := len(recording.Ended()); n != 1 {
		t.Fatalf("%d spans", n)
	}
	span := recording.Span(t, "GET /keys")
	got := telemetrytest.Attributes(span)
	if span.SpanKind() != trace.SpanKindServer || got["http.route"] != "/keys" ||
		got["http.response.status_code"] != "204" || got["http.request.method"] != "GET" {
		t.Errorf("kind %v, attributes %v", span.SpanKind(), got)
	}
	points := recording.Points(t, "http.server.request.duration")
	if points["http.request.method=GET,http.response.status_code=204,http.route=/keys"] != 1 || len(points) != 1 {
		t.Errorf("points %v", points)
	}
}
