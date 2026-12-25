package sink_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	common "go.opentelemetry.io/proto/otlp/common/v1"
	logs "go.opentelemetry.io/proto/otlp/logs/v1"
	resource "go.opentelemetry.io/proto/otlp/resource/v1"

	"distributed-systems/apps/logger-sidecar/internal/sink"
)

func str(s string) *common.AnyValue {
	return &common.AnyValue{Value: &common.AnyValue_StringValue{StringValue: s}}
}

func batch(bodies ...string) *collogs.ExportLogsServiceRequest {
	var records []*logs.LogRecord
	for _, body := range bodies {
		records = append(records, &logs.LogRecord{
			Body: str(body), SeverityText: "INFO", TimeUnixNano: 1_700_000_000_000_000_000,
			TraceId: []byte{0xab, 15: 1}, SpanId: []byte{0xcd, 7: 1},
			Attributes: []*common.KeyValue{{Key: "code", Value: &common.AnyValue{Value: &common.AnyValue_IntValue{IntValue: 7}}}},
		})
	}
	return &collogs.ExportLogsServiceRequest{ResourceLogs: []*logs.ResourceLogs{{
		Resource:  &resource.Resource{Attributes: []*common.KeyValue{{Key: "service.name", Value: str("auth-service")}}},
		ScopeLogs: []*logs.ScopeLogs{{LogRecords: records}},
	}}}
}

func TestStdoutWritesOneLinePerRecord(t *testing.T) {
	var out bytes.Buffer
	if err := (sink.Stdout{W: &out}).Send(t.Context(), batch("first", "second\nline")); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines %q", out.String())
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &got); err != nil {
		t.Fatal(err)
	}
	attributes, _ := got["attributes"].(map[string]any)
	if got["body"] != "first" || got["severity"] != "INFO" || got["service"] != "auth-service" ||
		got["time"] != "2023-11-14T22:13:20Z" || got["trace_id"] != "ab000000000000000000000000000001" ||
		got["span_id"] != "cd00000000000001" || attributes["code"] != float64(7) {
		t.Errorf("got %v", got)
	}
}
