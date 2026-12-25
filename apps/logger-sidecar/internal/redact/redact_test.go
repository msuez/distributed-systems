package redact_test

import (
	"encoding/json"
	"strings"
	"testing"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	common "go.opentelemetry.io/proto/otlp/common/v1"
	logs "go.opentelemetry.io/proto/otlp/logs/v1"
	resource "go.opentelemetry.io/proto/otlp/resource/v1"
	"google.golang.org/protobuf/encoding/protojson"

	"distributed-systems/apps/logger-sidecar/internal/redact"
)

var token = strings.Repeat("aB3-_", 9)[:43]

const jwt = "eyJhbGciOiJFUzI1NiJ9.eyJzdWIiOiIxIn0.c2lnbmF0dXJl"

func str(s string) *common.AnyValue {
	return &common.AnyValue{Value: &common.AnyValue_StringValue{StringValue: s}}
}

func kv(k string, v *common.AnyValue) *common.KeyValue { return &common.KeyValue{Key: k, Value: v} }

func list(kvs ...*common.KeyValue) *common.AnyValue {
	return &common.AnyValue{Value: &common.AnyValue_KvlistValue{KvlistValue: &common.KeyValueList{Values: kvs}}}
}

func array(vs ...*common.AnyValue) *common.AnyValue {
	return &common.AnyValue{Value: &common.AnyValue_ArrayValue{ArrayValue: &common.ArrayValue{Values: vs}}}
}

func redacted(t *testing.T, record *logs.LogRecord, attributes ...*common.KeyValue) string {
	t.Helper()
	request := &collogs.ExportLogsServiceRequest{ResourceLogs: []*logs.ResourceLogs{{
		Resource:  &resource.Resource{Attributes: attributes},
		ScopeLogs: []*logs.ScopeLogs{{LogRecords: []*logs.LogRecord{record}}},
	}}}
	redact.Request(request)
	raw, err := protojson.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestSensitiveKeysAreMaskedAtAnyDepthAndInAnyCase(t *testing.T) {
	var attributes []*common.KeyValue
	for _, key := range []string{"Password", "TOKEN", "rescue_token", "rescueToken", "Authorization", "cookie", "Set-Cookie", "user.Email", "newPassword", "access_token", "id-token", "x-api-key", "client_secret"} {
		attributes = append(attributes, kv(key, str("s3cr3t-"+key)))
	}
	nested := list(kv("request", array(list(kv("password", str("s3cr3t-nested"))))), kv("email", list(kv("a", str("s3cr3t-map")))))
	got := redacted(t, &logs.LogRecord{Attributes: attributes, Body: nested}, kv("token", str("s3cr3t-resource")))
	if strings.Contains(got, "s3cr3t") {
		t.Errorf("a secret is left: %s", got)
	}
}

func TestStringsLoseSecrets(t *testing.T) {
	cases := map[string]struct{ text, secret string }{
		"email":            {"signup of ada.lovelace+x@example.co.uk failed", "lovelace"},
		"encoded email":    {"GET /users?q=ada%40example.com", "example.com"},
		"jwt":              {"bad token " + jwt + ".", "eyJzdWIi"},
		"bearer":           {"header was Bearer abc.def-ghi", "abc.def"},
		"token in a query": {"GET /settings/password?token=" + token + "&x=1", token},
		"recovery path":    {"GET http://localhost:3000/auth/recovery/" + token + " 200", token},
		"URL credentials":  {"dial amqp://ds:hunter2@rabbit:5672", "hunter2"},
		"JSON body":        {`{"user":{"Password":"correct horse","ok":true}}`, "correct horse"},
		"JSON fragment":    {`received {"password": "correct \"horse\"", "a":1`, "horse"},
		"other path":       {"GET /settings/password/" + token, token},
		"encoded path":     {"GET /auth%2Frecovery%2F" + token, token},
		"odd path":         {"POST /AUTH/RECOVERY//" + token, token},
		"encoded query":    {"next=%2Fx%3Ftoken%3D" + token, token},
		"bare token":       {"got " + token + " again", token},
		"spaced pair":      {"password: hunter2 refused", "hunter2"},
		"inspected object": {"{ newPassword: 'correct horse' }", "horse"},
		"escaped JSON":     {`body {\"password\":\"correct horse\"}`, "horse"},
		"basic":            {"Authorization: Basic YWRhOmh1bnRlcjI=", "YWRh"},
		"cookie header":    {"Cookie: a=b1; session=c2d3", "c2d3"},
		"pair":             {"cookie=abc123 sent", "abc123"},
	}
	for name, c := range cases {
		if got := redact.String(c.text); strings.Contains(got, c.secret) || !strings.Contains(got, redact.Mask) {
			t.Errorf("%s: got %q", name, got)
		}
	}
}

func TestOrdinaryTextAndNumbersAreKept(t *testing.T) {
	for _, text := range []string{"service started", "user 0198a2b4-7c1e-7000-8000-000000000001 active", "a@b"} {
		if got := redact.String(text); got != text {
			t.Errorf("got %q, want %q", got, text)
		}
	}
	var body map[string]json.Number
	got := redact.String(`{"id":12345678901234567,"n":1.50}`)
	if err := json.Unmarshal([]byte(got), &body); err != nil || body["id"] != "12345678901234567" {
		t.Errorf("got %s, %v", got, err)
	}
}

func TestBodiesKeysAndBytesAreScrubbed(t *testing.T) {
	record := &logs.LogRecord{
		Body: str("mail to ada@example.com"),
		Attributes: []*common.KeyValue{
			kv("bob@example.com", str("x")),
			kv("raw", &common.AnyValue{Value: &common.AnyValue_BytesValue{BytesValue: []byte("eve@example.com")}}),
		},
		SeverityText: "carol@example.com", EventName: "dan@example.com",
	}
	got := redacted(t, record)
	for _, secret := range []string{"ada@", "bob@", "carol@", "dan@", "ZXZlQGV4YW1wbGUuY29t"} {
		if strings.Contains(got, secret) {
			t.Errorf("%s is left: %s", secret, got)
		}
	}
}
