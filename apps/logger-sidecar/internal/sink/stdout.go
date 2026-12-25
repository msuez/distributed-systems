// Package sink holds the destinations of the logs.
package sink

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"time"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	logs "go.opentelemetry.io/proto/otlp/logs/v1"
)

// Stdout writes one JSON line per record.
type Stdout struct{ W io.Writer }

type line struct {
	Time       string         `json:"time,omitempty"`
	Severity   string         `json:"severity,omitempty"`
	Service    any            `json:"service,omitempty"`
	Event      string         `json:"event,omitempty"`
	Body       any            `json:"body,omitempty"`
	Attributes map[string]any `json:"attributes,omitempty"`
	TraceID    string         `json:"trace_id,omitempty"`
	SpanID     string         `json:"span_id,omitempty"`
}

// Send implements pipeline.Sink.
func (s Stdout) Send(_ context.Context, batch *collogs.ExportLogsServiceRequest) error {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	for _, resource := range batch.GetResourceLogs() {
		service := values(resource.GetResource().GetAttributes())["service.name"]
		for _, scope := range resource.GetScopeLogs() {
			for _, record := range scope.GetLogRecords() {
				if err := encoder.Encode(toLine(service, record)); err != nil {
					return err
				}
			}
		}
	}
	_, err := s.W.Write(out.Bytes())
	return err
}

func toLine(service any, record *logs.LogRecord) line {
	at := record.GetTimeUnixNano()
	if at == 0 {
		at = record.GetObservedTimeUnixNano()
	}
	l := line{
		Severity: record.GetSeverityText(), Service: service, Event: record.GetEventName(),
		Body: plain(record.GetBody()), Attributes: values(record.GetAttributes()),
		TraceID: hex.EncodeToString(record.GetTraceId()), SpanID: hex.EncodeToString(record.GetSpanId()),
	}
	if at != 0 {
		l.Time = time.Unix(0, int64(at)).UTC().Format(time.RFC3339Nano) //nolint:gosec // a time in this century fits
	}
	return l
}
