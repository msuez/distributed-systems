package pipeline

import (
	"context"
	"log/slog"
	"time"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"

	"distributed-systems/apps/logger-sidecar/internal/redact"
)

type batch struct {
	request                *collogs.ExportLogsServiceRequest
	records, bytes, values int
}

// Run redacts and delivers until Close is called and the buffer is empty; ctx bounds every
// delivery, and what is left once it ends is counted as dropped.
func (p *Pipeline) Run(ctx context.Context) {
	current := batch{request: &collogs.ExportLogsServiceRequest{}}
	var due <-chan time.Time
	flush := func() {
		p.deliver(ctx, current)
		p.mu.Lock()
		p.queued -= int64(current.bytes)
		p.values -= current.values
		p.mu.Unlock()
		current, due = batch{request: &collogs.ExportLogsServiceRequest{}}, nil
	}
	for {
		select {
		case next, open := <-p.queue:
			if !open {
				flush()
				return
			}
			if current.records > 0 && current.bytes+next.size > p.limits.BatchBytes {
				flush()
			}
			redact.Request(next.request)
			current.request.ResourceLogs = append(current.request.ResourceLogs, next.request.GetResourceLogs()...)
			current.records += next.records
			current.bytes += next.size
			current.values += next.values
			if current.records >= p.limits.BatchRecords || current.bytes >= p.limits.BatchBytes {
				flush()
			} else if due == nil {
				due = time.After(p.limits.Interval)
			}
		case <-due:
			flush()
		}
	}
}

func (p *Pipeline) deliver(ctx context.Context, b batch) {
	if b.records == 0 {
		return
	}
	if ctx.Err() != nil {
		p.drop(shutdown, b.records)
		return
	}
	if err := p.sink.Send(ctx, b.request); err != nil {
		p.drop(sendFailed, b.records)
		slog.WarnContext(ctx, "batch not delivered", "records", b.records, "error", err)
	}
}
