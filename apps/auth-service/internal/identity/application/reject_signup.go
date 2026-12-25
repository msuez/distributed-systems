package application

import (
	"context"

	"github.com/google/uuid"
)

// RejectSignup compensates a registration whose contact was refused.
type RejectSignup struct {
	Tx    Transactor
	Inbox Inbox
	Sagas Sagas
	Users Registrations
	// Commands undoes what other services did.
	Commands Commands
}

// Execute does nothing for a repeated or late message.
func (r RejectSignup) Execute(ctx context.Context, messageID uuid.UUID, userID string) error {
	id, err := parseReplyUser(userID)
	if err != nil {
		return err
	}
	return r.Tx.InTx(ctx, func(ctx context.Context) error {
		if fresh, err := r.Inbox.Record(ctx, messageID); err != nil || !fresh {
			return err
		}
		return compensate(ctx, r.Sagas, r.Users, r.Commands, id)
	})
}
