// Package pipeline buffers log requests and hands them to a destination in batches.
package pipeline

import (
	"context"
	"maps"
	"sync"
	"time"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
)

// Why records are lost.
const (
	bufferFull = "buffer_full"
	sendFailed = "send_failed"
	shutdown   = "shutdown"
	// Whole requests: what they held is not known.
	refused = "refused_request"
)

// Sink delivers one batch.
type Sink interface {
	Send(ctx context.Context, batch *collogs.ExportLogsServiceRequest) error
}

// Limits bounds the batches, and what is held until it is delivered.
type Limits struct {
	QueuedRequests int
	QueuedValues   int
	QueuedBytes    int64
	BatchRecords   int
	BatchBytes     int
	Interval       time.Duration
}

type item struct {
	request               *collogs.ExportLogsServiceRequest
	size, values, records int
}

// Pipeline is a bounded buffer in front of a sink.
type Pipeline struct {
	sink   Sink
	limits Limits
	queue  chan item

	mu sync.Mutex
	// The rest is guarded by mu.
	queued  int64
	values  int
	closed  bool
	dropped map[string]int64
}

// New returns a pipeline that delivers to sink.
func New(sink Sink, limits Limits) *Pipeline {
	return &Pipeline{sink: sink, limits: limits, queue: make(chan item, limits.QueuedRequests), dropped: map[string]int64{}}
}

// Offer queues request without ever waiting for the sink, and reports whether there was room.
// What does not fit is dropped, so what was already accepted is kept. size is in bytes, and values
// is how many messages request holds at any depth: once decoded, they are what takes the memory.
func (p *Pipeline) Offer(request *collogs.ExportLogsServiceRequest, size, values int) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	reason, records := bufferFull, Records(request)
	switch {
	case p.closed:
		reason = shutdown
	case p.queued+int64(size) <= p.limits.QueuedBytes && p.values+values <= p.limits.QueuedValues:
		select {
		case p.queue <- item{request, size, values, records}:
			p.queued += int64(size)
			p.values += values
			return true
		default:
		}
	}
	p.dropped[reason] += int64(records)
	return false
}

// Refuse counts a request that was not decoded.
func (p *Pipeline) Refuse() { p.drop(refused, 1) }

// Close stops taking requests, so that Run returns once the buffer is empty.
func (p *Pipeline) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.closed {
		p.closed = true
		close(p.queue)
	}
}

// Dropped returns how many records were lost, by reason.
func (p *Pipeline) Dropped() map[string]int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return maps.Clone(p.dropped)
}

func (p *Pipeline) drop(reason string, records int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.dropped[reason] += int64(records)
}

// Records counts the log records of request.
func Records(request *collogs.ExportLogsServiceRequest) (n int) {
	for _, resource := range request.GetResourceLogs() {
		for _, scope := range resource.GetScopeLogs() {
			n += len(scope.GetLogRecords())
		}
	}
	return n
}
