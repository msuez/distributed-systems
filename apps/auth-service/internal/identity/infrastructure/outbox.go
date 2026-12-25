package infrastructure

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
	notificationv1 "distributed-systems/platform/libs/go/gen/notification/v1"
)

// Outbox stores commands next to the change that causes them.
type Outbox struct{ DB *postgres.DB }

// CreateContact implements application.Commands.
func (o Outbox) CreateContact(ctx context.Context, user domain.User) error {
	return o.add(ctx, "notification:create-contact", &notificationv1.CreateContactRequest{
		UserId: user.ID.String(), Name: user.Name, Email: user.Email,
	})
}

// DeleteContact implements application.Commands.
func (o Outbox) DeleteContact(ctx context.Context, userID uuid.UUID) error {
	return o.add(ctx, "notification:delete-contact", &notificationv1.DeleteContactRequest{UserId: userID.String()})
}

// add stores a command.
func (o Outbox) add(ctx context.Context, key string, command proto.Message) error {
	m, err := newMessage(ctx, command)
	if err != nil {
		return err
	}
	err = o.DB.From(ctx).Exec("INSERT INTO outbox (id, type, payload, headers) VALUES (?, ?, ?, ?::jsonb)",
		m.id, key, m.payload, m.headers).Error
	if err != nil {
		return fmt.Errorf("insert into outbox: %w", err)
	}
	return nil
}
