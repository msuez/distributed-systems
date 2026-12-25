package infrastructure

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
	"distributed-systems/platform/libs/go/events"
	identityv1 "distributed-systems/platform/libs/go/gen/identity/v1"
)

// EventOutbox stores events next to the change they report.
type EventOutbox struct{ DB *postgres.DB }

// UserRegistered implements application.Events. The key is the user id.
func (o EventOutbox) UserRegistered(ctx context.Context, userID uuid.UUID) error {
	m, err := newMessage(ctx, &identityv1.UserRegistered{UserId: userID.String()})
	if err != nil {
		return err
	}
	err = o.DB.From(ctx).Exec(
		"INSERT INTO event_outbox (id, topic, key, payload, headers) VALUES (?, ?, ?, ?, ?::jsonb)",
		m.id, events.UserRegistered, userID.String(), m.payload, m.headers).Error
	if err != nil {
		return fmt.Errorf("insert into event_outbox: %w", err)
	}
	return nil
}
