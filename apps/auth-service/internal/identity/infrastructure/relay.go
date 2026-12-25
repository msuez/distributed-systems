package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/dynamicpb"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
	"distributed-systems/platform/libs/go/rpc"
)

const (
	// The lock lasts as long as the transaction, so a relay that dies frees it.
	relayLock   = `SELECT pg_try_advisory_xact_lock(hashtextextended('auth.outbox', 0))`
	outboxBatch = `SELECT id, type, payload, headers FROM outbox ORDER BY id LIMIT ?`
	batchSize   = 50
)

// Requester publishes a command and returns once the broker has it.
type Requester interface {
	AsyncRequest(ctx context.Context, key string, body proto.Message, messageID uuid.UUID) error
}

// Relay publishes the outbox. Every replica runs one, and one at a time does the work, which
// keeps the order.
type Relay struct {
	DB        *postgres.DB
	Requester Requester
}

type outboxRow struct {
	ID      uuid.UUID
	Type    string
	Payload []byte
	Headers []byte
}

// Drain publishes one batch and removes what the broker confirmed. It stops at the first
// message that fails, so none overtakes it. A crash before the commit publishes them again.
func (r Relay) Drain(ctx context.Context) (int, error) {
	var published []uuid.UUID
	var failed error
	err := r.DB.InTx(ctx, func(ctx context.Context) error {
		tx := r.DB.From(ctx)
		var locked bool
		if err := tx.Raw(relayLock).Scan(&locked).Error; err != nil || !locked {
			return err
		}
		var rows []outboxRow
		if err := tx.Raw(outboxBatch, batchSize).Scan(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			if failed = r.publish(ctx, row); failed != nil {
				break
			}
			published = append(published, row.ID)
		}
		if len(published) == 0 {
			return nil
		}
		return tx.Exec("DELETE FROM outbox WHERE id IN ?", published).Error
	})
	if err != nil {
		return 0, fmt.Errorf("relay outbox: %w", err)
	}
	return len(published), failed
}

func (r Relay) publish(ctx context.Context, row outboxRow) error {
	_, method, err := rpc.Command(row.Type)
	if err != nil {
		return err
	}
	command := dynamicpb.NewMessage(method.Input())
	if err := proto.Unmarshal(row.Payload, command); err != nil {
		return fmt.Errorf("decode message %s: %w", row.ID, err)
	}
	trace := propagation.MapCarrier{}
	if err := json.Unmarshal(row.Headers, &trace); err != nil {
		return fmt.Errorf("decode headers of message %s: %w", row.ID, err)
	}
	ctx = propagation.TraceContext{}.Extract(ctx, trace)
	return r.Requester.AsyncRequest(ctx, row.Type, command, row.ID)
}
