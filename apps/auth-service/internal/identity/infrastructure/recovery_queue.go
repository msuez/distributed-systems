package infrastructure

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
)

const (
	recoveryLock   = `SELECT pg_try_advisory_xact_lock(hashtextextended('auth.recovery', 0))`
	oldestRecovery = `SELECT id, user_id FROM recovery_requests ORDER BY id LIMIT 1`
	// A password reset takes the same lock first, so the two never wait for each other in a circle.
	lockUser       = `SELECT status = 'active' FROM users WHERE id = ? FOR NO KEY UPDATE`
	removeRecovery = `DELETE FROM recovery_requests WHERE id = ? RETURNING created_at > now() - make_interval(secs => ?)`
	sentLately     = `SELECT EXISTS (SELECT 1 FROM recovery_tokens WHERE user_id = ? AND created_at > now() - make_interval(secs => ?))`
)

// Take implements application.RecoveryQueue.
func (r RecoveryRequests) Take(ctx context.Context) (application.RecoveryRequest, bool, error) {
	var none application.RecoveryRequest
	tx := r.DB.From(ctx)
	var locked, active, fresh, recent bool
	if err := tx.Raw(recoveryLock).Scan(&locked).Error; err != nil || !locked {
		return none, false, err
	}
	var next struct{ ID, UserID uuid.UUID }
	oldest := tx.Raw(oldestRecovery).Scan(&next)
	if oldest.Error != nil || oldest.RowsAffected == 0 {
		return none, false, oldest.Error
	}
	if err := tx.Raw(lockUser, next.UserID).Scan(&active).Error; err != nil {
		return none, false, fmt.Errorf("lock user: %w", err)
	}
	// A reset may have removed the request while this waited for the user, and then nothing is due.
	if err := tx.Raw(removeRecovery, next.ID, domain.RecoveryRequestLifetime.Seconds()).Scan(&fresh).Error; err != nil {
		return none, false, fmt.Errorf("remove recovery request: %w", err)
	}
	if err := tx.Raw(sentLately, next.UserID, domain.RescueTokenCooldown.Seconds()).Scan(&recent).Error; err != nil {
		return none, false, fmt.Errorf("look for a recent token: %w", err)
	}
	return application.RecoveryRequest{UserID: next.UserID, Due: active && fresh && !recent}, true, nil
}

// Cancel implements application.RecoveryCanceller.
func (r RecoveryRequests) Cancel(ctx context.Context, userID uuid.UUID) error {
	if err := r.DB.From(ctx).Exec("DELETE FROM recovery_requests WHERE user_id = ?", userID).Error; err != nil {
		return fmt.Errorf("cancel recovery requests: %w", err)
	}
	return nil
}
