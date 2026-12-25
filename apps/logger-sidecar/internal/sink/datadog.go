package sink

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"time"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	"google.golang.org/protobuf/proto"
)

const (
	attempts       = 3
	attemptTimeout = 2 * time.Second
	initialBackoff = 200 * time.Millisecond
)

// Datadog posts batches to the OTLP logs intake.
type Datadog struct {
	url, apiKey string
	client      *http.Client
	// Backoff is the wait before the first retry; it doubles each time.
	Backoff time.Duration
}

// NewDatadog returns a sink for the intake at url.
func NewDatadog(url, apiKey string) *Datadog {
	return &Datadog{url: url, apiKey: apiKey, Backoff: initialBackoff, client: &http.Client{
		Timeout: attemptTimeout,
		// A redirect would carry the key to wherever it points.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Send implements pipeline.Sink. Its errors never quote the request, which carries the key.
func (d *Datadog) Send(ctx context.Context, batch *collogs.ExportLogsServiceRequest) error {
	body, err := proto.Marshal(batch)
	if err != nil {
		return errors.New("datadog: batch cannot be encoded")
	}
	for attempt := 1; ; attempt++ {
		retry, err := d.post(ctx, body)
		if err == nil || !retry || attempt == attempts {
			return err
		}
		ceiling := d.Backoff << (attempt - 1)
		select {
		case <-ctx.Done():
			return err
		case <-time.After(ceiling/2 + rand.N(ceiling/2+1)): //nolint:gosec // jitter needs no secrecy
		}
	}
}

// post sends once and reports whether another attempt may succeed.
func (d *Datadog) post(ctx context.Context, body []byte) (retry bool, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, d.url, bytes.NewReader(body))
	if err != nil {
		return false, errors.New("datadog: the endpoint is not a URL")
	}
	request.Header.Set("Content-Type", "application/x-protobuf")
	request.Header.Set("dd-api-key", d.apiKey)
	response, err := d.client.Do(request) //nolint:gosec // the address is configuration
	if err != nil {
		return true, errors.New("datadog: the intake cannot be reached")
	}
	// Drained so the connection is used again.
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 1<<16))
	_ = response.Body.Close()
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return false, nil
	}
	retry = response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= 500
	return retry, fmt.Errorf("datadog: the intake answered %d", response.StatusCode)
}
