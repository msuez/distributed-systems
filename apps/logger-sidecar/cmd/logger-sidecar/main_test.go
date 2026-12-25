package main

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	common "go.opentelemetry.io/proto/otlp/common/v1"
	logs "go.opentelemetry.io/proto/otlp/logs/v1"
	"google.golang.org/protobuf/proto"

	"distributed-systems/platform/libs/go/telemetry/telemetrytest"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	return listener.Addr().String()
}

func build(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "logger-sidecar")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".").CombinedOutput(); err != nil { //nolint:gosec // our own source
		t.Fatal(string(out))
	}
	return binary
}

// run starts the sidecar and waits until its own health check passes.
func run(t *testing.T, binary string, env ...string) (addr string, process *exec.Cmd, output *bytes.Buffer) {
	t.Helper()
	addr, output = freeAddr(t), &bytes.Buffer{}
	env = append([]string{"LISTEN_ADDR=" + addr}, env...)
	process = exec.Command(binary) //nolint:gosec,noctx // the binary just built; stopped below
	process.Env, process.Stdout, process.Stderr = env, output, output
	if err := process.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = process.Process.Kill() })
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		check := exec.CommandContext(t.Context(), binary, "healthcheck") //nolint:gosec // same binary
		check.Env = env
		if check.Run() == nil {
			return addr, process, output
		}
		if time.Now().After(deadline) {
			t.Fatal("not healthy: ", output.String())
		}
	}
}

func post(t *testing.T, addr string) {
	t.Helper()
	raw, err := proto.Marshal(&collogs.ExportLogsServiceRequest{ResourceLogs: []*logs.ResourceLogs{{ScopeLogs: []*logs.ScopeLogs{{
		LogRecords: []*logs.LogRecord{{Body: &common.AnyValue{Value: &common.AnyValue_StringValue{StringValue: "hello ada@example.com"}}}},
	}}}}})
	if err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+addr+"/v1/logs", bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/x-protobuf")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatal(response.Status)
	}
}

// terminate expects a clean exit within the flush time.
func terminate(t *testing.T, process *exec.Cmd) {
	t.Helper()
	if err := process.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- process.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(7 * time.Second):
		t.Fatal("did not stop")
	}
}

func TestTheSidecarFlushesOnSIGTERMAndStaysHarmless(t *testing.T) {
	binary := build(t)
	received := make(chan []byte, 10)
	intake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received <- body
		w.WriteHeader(http.StatusAccepted)
	}))
	defer intake.Close()

	t.Run("stdout without a key", func(t *testing.T) {
		addr, process, output := run(t, binary)
		post(t, addr)
		terminate(t, process)
		if got := output.String(); !strings.Contains(got, `"body":"hello [REDACTED]"`) {
			t.Errorf("output %s", got)
		}
	})
	t.Run("Datadog with a key, flushed before the batch is due", func(t *testing.T) {
		addr, process, output := run(t, binary, "DD_API_KEY=the-key", "DD_LOGS_ENDPOINT="+intake.URL)
		post(t, addr)
		terminate(t, process)
		select {
		case body := <-received:
			if bytes.Contains(body, []byte("ada@")) || !bytes.Contains(body, []byte("hello")) {
				t.Errorf("sent %q", body)
			}
		default:
			t.Error("nothing was flushed")
		}
		if got := output.String(); strings.Contains(got, "the-key") {
			t.Errorf("the key was written: %s", got)
		}
	})
	t.Run("a dead destination keeps neither the app nor the shutdown waiting", func(t *testing.T) {
		addr, process, _ := run(t, binary, "DD_API_KEY=the-key", "DD_LOGS_ENDPOINT=http://10.255.255.1/v1/logs")
		began := time.Now()
		for range 50 {
			post(t, addr)
		}
		if time.Since(began) > 2*time.Second {
			t.Error("receiving was slowed")
		}
		terminate(t, process)
	})
	t.Run("a key without an endpoint falls back to stdout", func(t *testing.T) {
		addr, process, output := run(t, binary, "DD_API_KEY=the-key")
		post(t, addr)
		terminate(t, process)
		if got := output.String(); !strings.Contains(got, `"body":"hello [REDACTED]"`) || strings.Contains(got, "the-key") {
			t.Errorf("output %s", got)
		}
	})
	t.Run("drops are a metric", func(t *testing.T) {
		collector := telemetrytest.NewCollector(t)
		addr, process, _ := run(t, binary, "DD_API_KEY=the-key", "DD_LOGS_ENDPOINT=http://127.0.0.1:1/v1/logs",
			"OTEL_EXPORTER_OTLP_ENDPOINT="+collector.URL, "OTEL_SERVICE_NAME=logger-sidecar")
		post(t, addr)
		terminate(t, process)
		got := collector.Metrics()
		for _, want := range []string{"ds.logs.dropped", "send_failed", "logger-sidecar"} {
			if !strings.Contains(got, want) {
				t.Errorf("metrics lack %s: %s", want, got)
			}
		}
		if collector.Logs() != "" || collector.Traces() != "" {
			t.Error("the sidecar exported its own logs or traces")
		}
	})
}
