package infrastructure

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

const (
	oldMessages    = `DELETE FROM inbox WHERE message_id < ?`
	inboxRetention = 7 * 24 * time.Hour
)

// Inbox records handled messages in PostgreSQL.
type Inbox struct{ DB *postgres.DB }

// Record implements application.Inbox. A concurrent delivery of the same message waits here
// until the first one commits or rolls back.
func (i Inbox) Record(ctx context.Context, messageID uuid.UUID) (bool, error) {
	result := i.DB.From(ctx).Exec("INSERT INTO inbox (message_id) VALUES (?) ON CONFLICT DO NOTHING", messageID)
	if result.Error != nil {
		return false, fmt.Errorf("record message: %w", result.Error)
	}
	return result.RowsAffected == 1, nil
}

// RemoveOld forgets the messages created more than inboxRetention ago, long after the last
// redelivery. A UUIDv7 starts with its creation time in milliseconds.
func (i Inbox) RemoveOld(ctx context.Context) error {
	var boundary uuid.UUID
	millis := time.Now().Add(-inboxRetention).UnixMilli()
	for n := range 6 {
		boundary[n] = byte(millis >> (40 - 8*n)) //nolint:gosec // keeping one byte is the point
	}
	return i.DB.From(ctx).Exec(oldMessages, boundary).Error
}
