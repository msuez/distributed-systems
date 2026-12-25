package pipeline_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	common "go.opentelemetry.io/proto/otlp/common/v1"
	logs "go.opentelemetry.io/proto/otlp/logs/v1"

	"distributed-systems/apps/logger-sidecar/internal/pipeline"
)

type recorder struct {
	mu      sync.Mutex
	batches [][]string
	block   chan struct{}
	err     error
}

func (r *recorder) Send(ctx context.Context, batch *collogs.ExportLogsServiceRequest) error {
	if r.block != nil {
		select {
		case <-r.block:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	var bodies []string
	for _, rl := range batch.GetResourceLogs() {
		for _, sl := range rl.GetScopeLogs() {
			for _, record := range sl.GetLogRecords() {
				bodies = append(bodies, record.GetBody().GetStringValue())
			}
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.batches = append(r.batches, bodies)
	return r.err
}

func (r *recorder) sent() [][]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([][]string(nil), r.batches...)
}

func request(bodies ...string) *collogs.ExportLogsServiceRequest {
	var records []*logs.LogRecord
	for _, body := range bodies {
		records = append(records, &logs.LogRecord{Body: &common.AnyValue{Value: &common.AnyValue_StringValue{StringValue: body}}})
	}
	return &collogs.ExportLogsServiceRequest{ResourceLogs: []*logs.ResourceLogs{{ScopeLogs: []*logs.ScopeLogs{{LogRecords: records}}}}}
}

func limits() pipeline.Limits {
	return pipeline.Limits{QueuedRequests: 2, QueuedValues: 100, QueuedBytes: 1000, BatchRecords: 3, BatchBytes: 1000, Interval: time.Hour}
}

func start(t *testing.T, p *pipeline.Pipeline) (stop func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { p.Run(context.Background()); close(done) }()
	return func() {
		p.Close()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("the pipeline did not stop")
		}
	}
}

func eventually(t *testing.T, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(2 * time.Second); !ok(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("condition not met")
		}
	}
}

func TestAFullBufferDropsTheNewestAndCountsItsRecords(t *testing.T) {
	sink := &recorder{}
	p := pipeline.New(sink, limits())
	if !p.Offer(request("a"), 1, 1) || !p.Offer(request("b"), 1, 1) {
		t.Fatal("there was room")
	}
	if p.Offer(request("c", "d"), 1, 1) {
		t.Error("accepted beyond the request limit")
	}
	start(t, p)()
	if got := p.Dropped()["buffer_full"]; got != 2 {
		t.Errorf("dropped %d, want 2", got)
	}
	if got := sink.sent(); len(got) != 1 || len(got[0]) != 2 || got[0][0] != "a" || got[0][1] != "b" {
		t.Errorf("sent %v", got)
	}
}

func TestTheBufferIsBoundedInBytes(t *testing.T) {
	p := pipeline.New(&recorder{}, limits())
	if !p.Offer(request("a"), 900, 1) || p.Offer(request("b"), 200, 1) {
		t.Error("the byte limit was not applied")
	}
}

// Decoded values take many times their encoded size, so bytes alone do not bound the memory.
func TestTheBufferIsBoundedInValuesUntilTheyAreDelivered(t *testing.T) {
	sink := &recorder{block: make(chan struct{})}
	l := limits()
	l.QueuedValues, l.Interval = 2, time.Millisecond
	p := pipeline.New(sink, l)
	stop := start(t, p)
	if !p.Offer(request("a"), 1, 2) {
		t.Fatal("there was room")
	}
	time.Sleep(20 * time.Millisecond) // taken from the queue, and stuck in the sink
	if p.Offer(request("b"), 1, 1) {
		t.Error("the value limit was not applied")
	}
	close(sink.block)
	eventually(t, func() bool { return p.Offer(request("c"), 1, 1) })
	stop()
}

func TestRefusedRequestsAreCounted(t *testing.T) {
	p := pipeline.New(&recorder{}, limits())
	p.Refuse()
	if got := p.Dropped()["refused_request"]; got != 1 {
		t.Errorf("dropped %d, want 1", got)
	}
}

func TestBatchesBySizeAndByTime(t *testing.T) {
	sink := &recorder{}
	l := limits()
	l.QueuedRequests, l.Interval = 10, 20*time.Millisecond
	p := pipeline.New(sink, l)
	defer start(t, p)()
	p.Offer(request("a", "b", "c"), 1, 1)
	p.Offer(request("d"), 1, 1)
	eventually(t, func() bool { return len(sink.sent()) == 2 })
	if got := sink.sent(); len(got[0]) != 3 || len(got[1]) != 1 {
		t.Errorf("sent %v", got)
	}
}

func TestAStuckDestinationNeverSlowsOffering(t *testing.T) {
	sink := &recorder{block: make(chan struct{})}
	l := limits()
	l.Interval = time.Millisecond
	p := pipeline.New(sink, l)
	stop := start(t, p)
	began := time.Now()
	for range 1000 {
		p.Offer(request("x"), 1, 1)
	}
	if time.Since(began) > time.Second {
		t.Error("offering waited for the destination")
	}
	if p.Dropped()["buffer_full"] == 0 {
		t.Error("nothing counted as dropped")
	}
	close(sink.block)
	stop()
}

func TestFailedDeliveriesAreCounted(t *testing.T) {
	p := pipeline.New(&recorder{err: errors.New("no")}, limits())
	p.Offer(request("a", "b"), 1, 1)
	start(t, p)()
	if got := p.Dropped()["send_failed"]; got != 2 {
		t.Errorf("dropped %d, want 2", got)
	}
}

func TestOfferAfterCloseIsRefused(t *testing.T) {
	p := pipeline.New(&recorder{}, limits())
	p.Close()
	if p.Offer(request("a"), 1, 1) || p.Dropped()["shutdown"] != 1 {
		t.Errorf("dropped %v", p.Dropped())
	}
}

func TestRecordsAreRedactedBeforeDelivery(t *testing.T) {
	sink := &recorder{}
	p := pipeline.New(sink, limits())
	p.Offer(request("to ada@example.com"), 1, 1)
	start(t, p)()
	if got := sink.sent(); len(got) != 1 || got[0][0] != "to [REDACTED]" {
		t.Errorf("sent %v", got)
	}
}
