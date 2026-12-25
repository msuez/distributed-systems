package receiver_test

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"testing"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	common "go.opentelemetry.io/proto/otlp/common/v1"
	logs "go.opentelemetry.io/proto/otlp/logs/v1"
	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/logger-sidecar/internal/receiver"
)

const (
	maxBytes  = 1024
	maxValues = 10
)

type buffer struct {
	room    bool
	got     []*collogs.ExportLogsServiceRequest
	values  int
	refused int
}

func (b *buffer) Offer(r *collogs.ExportLogsServiceRequest, _, values int) bool {
	b.got, b.values = append(b.got, r), values
	return b.room
}

func (b *buffer) Refuse() { b.refused++ }

func payload(t *testing.T) []byte {
	t.Helper()
	raw, err := proto.Marshal(&collogs.ExportLogsServiceRequest{ResourceLogs: []*logs.ResourceLogs{{
		ScopeLogs: []*logs.ScopeLogs{{LogRecords: []*logs.LogRecord{{SeverityText: "INFO"}, {SeverityText: "WARN"}}}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// values returns a record of n empty attributes, which are tiny until they are decoded.
func values(t *testing.T, n int) []byte {
	t.Helper()
	attributes := make([]*common.KeyValue, n)
	for i := range attributes {
		attributes[i] = &common.KeyValue{}
	}
	raw, err := proto.Marshal(&collogs.ExportLogsServiceRequest{ResourceLogs: []*logs.ResourceLogs{{
		ScopeLogs: []*logs.ScopeLogs{{LogRecords: []*logs.LogRecord{{Attributes: attributes}}}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func zipped(t *testing.T, raw []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	w := gzip.NewWriter(&out)
	if _, err := w.Write(raw); err != nil || w.Close() != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

type post struct {
	body                  []byte
	contentType, encoding string
}

func serve(t *testing.T, room bool, p post) (*httptest.ResponseRecorder, *buffer) {
	t.Helper()
	b := &buffer{room: room}
	handler := receiver.Handler(b, maxBytes, maxValues)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/logs", bytes.NewReader(p.body))
	if p.contentType == "" {
		p.contentType = "application/x-protobuf"
	}
	request.Header.Set("Content-Type", p.contentType)
	if p.encoding != "" {
		request.Header.Set("Content-Encoding", p.encoding)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response, b
}

func TestAcceptsPlainAndGzipProtobuf(t *testing.T) {
	for _, p := range []post{{body: payload(t)}, {body: zipped(t, payload(t)), encoding: "gzip"}} {
		response, got := serve(t, true, p)
		if response.Code != http.StatusOK || len(got.got) != 1 || len(got.got[0].GetResourceLogs()) != 1 {
			t.Errorf("encoding %q: status %d, requests %d", p.encoding, response.Code, len(got.got))
		}
		// One resource, one scope and two records.
		if got.values != 4 || got.refused != 0 {
			t.Errorf("values %d, refused %d", got.values, got.refused)
		}
	}
}

func TestADroppedRequestIsAnsweredAsRejectedRecords(t *testing.T) {
	response, _ := serve(t, false, post{body: payload(t)})
	var reply collogs.ExportLogsServiceResponse
	if err := proto.Unmarshal(response.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK || reply.GetPartialSuccess().GetRejectedLogRecords() != 2 {
		t.Errorf("status %d, reply %v", response.Code, &reply)
	}
}

func TestRefusals(t *testing.T) {
	big := bytes.Repeat([]byte{0}, maxBytes+1)
	cases := map[string]struct {
		post post
		want int
	}{
		"too large":             {post{body: big}, http.StatusRequestEntityTooLarge},
		"too large once opened": {post{body: zipped(t, big), encoding: "gzip"}, http.StatusRequestEntityTooLarge},
		"too many values":       {post{body: values(t, maxValues+1)}, http.StatusRequestEntityTooLarge},
		"not gzip":              {post{body: []byte("x"), encoding: "gzip"}, http.StatusBadRequest},
		"unknown encoding":      {post{body: payload(t), encoding: "br"}, http.StatusUnsupportedMediaType},
		"JSON":                  {post{body: []byte("{}"), contentType: "application/json"}, http.StatusUnsupportedMediaType},
		"not protobuf":          {post{body: []byte{0xff, 0xff}}, http.StatusBadRequest},
	}
	for name, c := range cases {
		if response, got := serve(t, true, c.post); response.Code != c.want || len(got.got) != 0 || got.refused != 1 {
			t.Errorf("%s: status %d, want %d; queued %d", name, response.Code, c.want, len(got.got))
		}
	}
}

func TestHealth(t *testing.T) {
	response := httptest.NewRecorder()
	receiver.Handler(&buffer{}, maxBytes, maxValues).ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Errorf("status %d", response.Code)
	}
}
