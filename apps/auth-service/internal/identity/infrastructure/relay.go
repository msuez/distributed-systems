package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/propagation"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

const batchSize = 50

// queue is one outbox table. Every replica relays each, and one at a time does the work, which
// keeps the order.
type queue struct {
	name string
	// The lock lasts as long as the transaction, so a relay that dies frees it.
	lock, batch, remove string
}

type outboxRow struct {
	ID      uuid.UUID
	Type    string // the command, or the topic of an event
	Key     string // of an event
	Payload []byte
	Headers []byte
}

func (row outboxRow) trace() (propagation.MapCarrier, error) {
	trace := propagation.MapCarrier{}
	if err := json.Unmarshal(row.Headers, &trace); err != nil {
		return nil, fmt.Errorf("decode headers of message %s: %w", row.ID, err)
	}
	return trace, nil
}

// publishRows publishes rows in order and returns how many, from the first, the broker confirmed.
type publishRows func(ctx context.Context, rows []outboxRow) (int, error)

// drain publishes one batch of q and removes what the broker confirmed. The rest stays, so nothing
// overtakes a message that failed. A crash before the commit publishes them again.
func drain(ctx context.Context, db *postgres.DB, q queue, publish publishRows) (int, error) {
	var published int
	var failed error
	err := db.InTx(ctx, func(ctx context.Context) error {
		tx := db.From(ctx)
		var locked bool
		if err := tx.Raw(q.lock).Scan(&locked).Error; err != nil || !locked {
			return err
		}
		var rows []outboxRow
		if err := tx.Raw(q.batch, batchSize).Scan(&rows).Error; err != nil || len(rows) == 0 {
			return err
		}
		published, failed = publish(ctx, rows)
		if published == 0 {
			return nil
		}
		ids := make([]uuid.UUID, published)
		for i, row := range rows[:published] {
			ids[i] = row.ID
		}
		return tx.Exec(q.remove, ids).Error
	})
	if err != nil {
		return 0, fmt.Errorf("relay %s: %w", q.name, err)
	}
	return published, failed
}
