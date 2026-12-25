package infrastructure

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/dynamicpb"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
	"distributed-systems/platform/libs/go/rpc"
)

const outboxBatch = `SELECT id, type, payload, headers FROM outbox ORDER BY id LIMIT ?`

var commandQueue = queue{
	name:   "outbox",
	lock:   `SELECT pg_try_advisory_xact_lock(hashtextextended('auth.outbox', 0))`,
	batch:  outboxBatch,
	remove: `DELETE FROM outbox WHERE id IN ?`,
}

// Requester publishes a command and returns once the broker has it.
type Requester interface {
	AsyncRequest(ctx context.Context, key string, body proto.Message, messageID uuid.UUID) error
}

// Relay publishes the outbox of commands.
type Relay struct {
	DB        *postgres.DB
	Requester Requester
}

// Drain publishes one batch and removes what the broker confirmed.
func (r Relay) Drain(ctx context.Context) (int, error) {
	return drain(ctx, r.DB, commandQueue, r.publish)
}

// Run drains the outbox until ctx ends.
func (r Relay) Run(ctx context.Context) error { return relayUntil(ctx, commandQueue.name, r.Drain) }

// publish sends one command at a time and stops at the first that fails.
func (r Relay) publish(ctx context.Context, rows []outboxRow) (int, error) {
	for i, row := range rows {
		if err := r.send(ctx, row); err != nil {
			return i, err
		}
	}
	return len(rows), nil
}

func (r Relay) send(ctx context.Context, row outboxRow) error {
	_, method, err := rpc.Command(row.Type)
	if err != nil {
		return err
	}
	command := dynamicpb.NewMessage(method.Input())
	if err := proto.Unmarshal(row.Payload, command); err != nil {
		return fmt.Errorf("decode message %s: %w", row.ID, err)
	}
	trace, err := row.trace()
	if err != nil {
		return err
	}
	ctx = propagation.TraceContext{}.Extract(ctx, trace)
	return r.Requester.AsyncRequest(ctx, row.Type, command, row.ID)
}
