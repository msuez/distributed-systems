package application

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// compensate gives up on a registration that is still waiting, in the transaction of ctx. It
// does nothing when the saga has ended.
func compensate(ctx context.Context, sagas Sagas, users Registrations, commands Commands, userID uuid.UUID) error {
	if changed, err := sagas.Finish(ctx, userID, domain.SagaCompensated); err != nil || !changed {
		return err
	}
	if err := users.Reject(ctx, userID); err != nil {
		return err
	}
	return commands.DeleteContact(ctx, userID)
}

// parseReplyUser reads the user a reply is about.
func parseReplyUser(userID string) (uuid.UUID, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("reply does not name a user: %w", err)
	}
	return id, nil
}
