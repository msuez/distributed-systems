package application

import (
	"context"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// CompleteSignup activates a user whose contact was created, and announces it.
type CompleteSignup struct {
	Tx       Transactor
	Inbox    Inbox
	Sagas    Sagas
	Users    Registrations
	Listings Listings
	Events   Events
}

// Execute does nothing for a repeated or late message.
func (c CompleteSignup) Execute(ctx context.Context, messageID uuid.UUID, userID string) error {
	id, err := parseReplyUser(userID)
	if err != nil {
		return err
	}
	err = c.Tx.InTx(ctx, func(ctx context.Context) error {
		if fresh, err := c.Inbox.Record(ctx, messageID); err != nil || !fresh {
			return err
		}
		if changed, err := c.Sagas.Finish(ctx, id, domain.SagaCompleted); err != nil || !changed {
			return err
		}
		if err := c.Users.Activate(ctx, id); err != nil {
			return err
		}
		return c.Events.UserRegistered(ctx, id)
	})
	if err != nil {
		return err
	}
	// Also for a message seen before: the first attempt may have died right after its commit.
	c.Listings.Expire(context.WithoutCancel(ctx))
	return nil
}
