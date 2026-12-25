package sink_test

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/logger-sidecar/internal/sink"
)

const apiKey = "dd-key-that-must-stay-secret" //nolint:gosec // a fake key

// intake answers with statuses in turn, then 202.
func intake(t *testing.T, statuses ...int) (url string, calls *atomic.Int32) {
	t.Helper()
	calls = &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(calls.Add(1))
		body, _ := io.ReadAll(r.Body)
		var got collogs.ExportLogsServiceRequest
		if r.Method != http.MethodPost || r.Header.Get("dd-api-key") != apiKey ||
			r.Header.Get("Content-Type") != "application/x-protobuf" || proto.Unmarshal(body, &got) != nil ||
			!proto.Equal(&got, batch("hello")) {
			t.Error("unexpected request", r.Method, r.Header)
		}
		status := http.StatusAccepted
		if n <= len(statuses) {
			status = statuses[n-1]
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(server.Close)
	return server.URL, calls
}

func send(t *testing.T, url string) error {
	t.Helper()
	datadog := sink.NewDatadog(url, apiKey)
	datadog.Backoff = time.Millisecond
	return datadog.Send(t.Context(), batch("hello"))
}

func TestDatadogRetries(t *testing.T) {
	cases := map[string]struct {
		statuses []int
		calls    int32
		fails    bool
	}{
		"accepted":            {nil, 1, false},
		"ok":                  {[]int{200}, 1, false},
		"after 429 and 503":   {[]int{429, 503}, 3, false},
		"gives up":            {[]int{500, 500, 500, 500}, 3, true},
		"refused, no retries": {[]int{403}, 1, true},
	}
	for name, c := range cases {
		url, calls := intake(t, c.statuses...)
		err := send(t, url)
		if calls.Load() != c.calls || (err != nil) != c.fails {
			t.Errorf("%s: %d calls, error %v", name, calls.Load(), err)
		}
	}
}

func TestDatadogRetriesNetworkFailuresAndNeverNamesTheKey(t *testing.T) {
	var logged bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	for _, url := range []string{"http://127.0.0.1:1", "://bad", "http://127.0.0.1:1/" + apiKey} {
		err := send(t, url)
		if err == nil || strings.Contains(err.Error(), apiKey) {
			t.Errorf("%s: %v", url, err)
		}
	}
	if strings.Contains(logged.String(), apiKey) {
		t.Errorf("logged %s", logged.String())
	}
}

func TestDatadogDoesNotFollowRedirectsWithTheKey(t *testing.T) {
	var leaked atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { leaked.Add(1) }))
	defer other.Close()
	server := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
	defer server.Close()
	if err := send(t, server.URL); err == nil || leaked.Load() != 0 {
		t.Errorf("error %v, requests elsewhere %d", err, leaked.Load())
	}
}
