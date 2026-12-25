package infrastructure

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

const queueRecovery = `INSERT INTO recovery_requests (id, user_id)
SELECT ?, id FROM users WHERE email = ? AND status = 'active'`

// RecoveryRequests stores the queue of rescue links to send.
type RecoveryRequests struct{ DB *postgres.DB }

// Add implements application.RecoveryRequests.
func (r RecoveryRequests) Add(ctx context.Context, email string) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	if err := r.DB.From(ctx).Exec(queueRecovery, id, email).Error; err != nil {
		return fmt.Errorf("queue recovery: %w", err)
	}
	return nil
}
