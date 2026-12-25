package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
	"distributed-systems/platform/libs/go/events"
)

var eventQueue = queue{
	name:   "event_outbox",
	lock:   `SELECT pg_try_advisory_xact_lock(hashtextextended('auth.event_outbox', 0))`,
	batch:  `SELECT id, topic AS type, key, payload, headers FROM event_outbox ORDER BY id LIMIT ?`,
	remove: `DELETE FROM event_outbox WHERE id IN ?`,
}

// Publisher publishes events and reports how many, from the first, the broker has.
type Publisher interface {
	Publish(ctx context.Context, events ...events.Event) (int, error)
}

// EventRelay publishes the outbox of events.
type EventRelay struct {
	DB        *postgres.DB
	Publisher Publisher
}

// Drain publishes one batch and removes what the broker acknowledged.
func (r EventRelay) Drain(ctx context.Context) (int, error) {
	return drain(ctx, r.DB, eventQueue, r.publish)
}

// Run drains the outbox until ctx ends.
func (r EventRelay) Run(ctx context.Context) error { return relayUntil(ctx, eventQueue.name, r.Drain) }

// publish sends the whole batch at once. A row that cannot be decoded holds back those after it.
func (r EventRelay) publish(ctx context.Context, rows []outboxRow) (int, error) {
	batch := make([]events.Event, 0, len(rows))
	var undecodable error
	for _, row := range rows {
		event, err := decodeEvent(row)
		if err != nil {
			undecodable = err
			break
		}
		batch = append(batch, event)
	}
	published, err := r.Publisher.Publish(ctx, batch...)
	return published, errors.Join(err, undecodable)
}

func decodeEvent(row outboxRow) (events.Event, error) {
	body, err := events.New(row.Type)
	if err != nil {
		return events.Event{}, err
	}
	if err := proto.Unmarshal(row.Payload, body); err != nil {
		return events.Event{}, fmt.Errorf("decode message %s: %w", row.ID, err)
	}
	trace, err := row.trace()
	if err != nil {
		return events.Event{}, err
	}
	return events.Event{
		Topic: row.Type, Key: row.Key, ID: row.ID, Body: body, Traceparent: trace.Get("traceparent"),
	}, nil
}
