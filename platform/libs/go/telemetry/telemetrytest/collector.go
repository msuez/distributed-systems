// Package telemetrytest is a fake OTLP/HTTP collector for tests.
package telemetrytest

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	logs "go.opentelemetry.io/proto/otlp/logs/v1"
	trace "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
)

// Collector keeps what was exported to it.
type Collector struct {
	URL string

	mu      sync.Mutex
	traces  []*coltrace.ExportTraceServiceRequest
	metrics []*colmetrics.ExportMetricsServiceRequest
	logs    []*collogs.ExportLogsServiceRequest
}

// NewCollector serves until the test ends.
func NewCollector(t testing.TB) *Collector {
	t.Helper()
	c := &Collector{}
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		var body io.Reader = r.Body
		if r.Header.Get("Content-Encoding") == "gzip" {
			opened, err := gzip.NewReader(r.Body)
			if err != nil {
				t.Error(err)
				return
			}
			body = opened
		}
		raw, err := io.ReadAll(body)
		if err == nil {
			err = c.keep(r.URL.Path, raw)
		}
		if err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	c.URL = server.URL
	return c
}

func (c *Collector) keep(path string, raw []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch path {
	case "/v1/traces":
		request := &coltrace.ExportTraceServiceRequest{}
		c.traces = append(c.traces, request)
		return proto.Unmarshal(raw, request)
	case "/v1/metrics":
		request := &colmetrics.ExportMetricsServiceRequest{}
		c.metrics = append(c.metrics, request)
		return proto.Unmarshal(raw, request)
	default:
		request := &collogs.ExportLogsServiceRequest{}
		c.logs = append(c.logs, request)
		return proto.Unmarshal(raw, request)
	}
}

func text[T proto.Message](c *Collector, requests *[]T) (all string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, request := range *requests {
		all += prototext.Format(request)
	}
	return all
}

// Traces returns every exported trace as text.
func (c *Collector) Traces() string { return text(c, &c.traces) }

// Metrics returns every exported metric as text.
func (c *Collector) Metrics() string { return text(c, &c.metrics) }

// Logs returns every exported log record as text.
func (c *Collector) Logs() string { return text(c, &c.logs) }

// Spans returns every exported span.
func (c *Collector) Spans() (spans []*trace.Span) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, request := range c.traces {
		for _, resource := range request.GetResourceSpans() {
			for _, scope := range resource.GetScopeSpans() {
				spans = append(spans, scope.GetSpans()...)
			}
		}
	}
	return spans
}

// LogRecords returns every exported log record.
func (c *Collector) LogRecords() (records []*logs.LogRecord) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, request := range c.logs {
		for _, resource := range request.GetResourceLogs() {
			for _, scope := range resource.GetScopeLogs() {
				records = append(records, scope.GetLogRecords()...)
			}
		}
	}
	return records
}
