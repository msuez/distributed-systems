package events

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/twmb/franz-go/pkg/kgo"
)

// Publish sends events in the order given and returns once all in-sync replicas have them. It
// returns how many, counted from the first, were acknowledged; with an error, the caller publishes
// the rest again. One that was not counted may have arrived all the same. It never retries past its
// time limit, and nothing is left to be sent after it returns.
func (c *Client) Publish(ctx context.Context, events ...Event) (int, error) {
	records := make([]*kgo.Record, len(events))
	for i, event := range events {
		record, err := c.record(event)
		if err != nil {
			return 0, fmt.Errorf("events: %w", err)
		}
		records[i] = record
	}
	spans := startSends(ctx, events, records)
	acknowledged, err := c.publish(ctx, records)
	endSends(spans, acknowledged, err)
	return acknowledged, err
}

// publish sends the encoded records, one publish at a time.
func (c *Client) publish(ctx context.Context, records []*kgo.Record) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()
	select {
	case c.turn <- struct{}{}:
		defer func() { <-c.turn }()
	case <-ctx.Done():
		return 0, fmt.Errorf("events: publish: %w", ctx.Err())
	}
	acknowledged, err := c.send(ctx, records)
	if err != nil {
		// What is still buffered must not be sent after the caller published it again.
		c.reset()
		return acknowledged, fmt.Errorf("events: publish: %w", errors.Join(err, ctx.Err()))
	}
	return acknowledged, nil
}

func (c *Client) send(ctx context.Context, records []*kgo.Record) (int, error) {
	producer, err := c.open()
	if err != nil {
		return 0, err
	}
	// A record that is on its way cannot be cancelled, so closing is what bounds the wait.
	stop := context.AfterFunc(ctx, producer.Close)
	defer stop()
	if err := c.createTopics(ctx, records); err != nil {
		return 0, err
	}
	failures := make([]error, len(records))
	var pending sync.WaitGroup
	for i, record := range records {
		pending.Add(1)
		producer.Produce(ctx, record, func(_ *kgo.Record, err error) {
			failures[i] = err
			pending.Done()
		})
	}
	pending.Wait()
	for i, err := range failures {
		if err != nil {
			return i, err
		}
	}
	return len(records), nil
}
