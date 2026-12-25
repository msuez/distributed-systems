package infrastructure

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

const (
	activateUser = `UPDATE users SET status = 'active', updated_at = now() WHERE id = ?`
	// Nothing personal is kept of a rejected registration. The partial unique index leaves
	// rejected rows out, so their empty emails do not collide.
	rejectUser = `UPDATE users SET status = 'rejected', name = '', email = '', password_hash = '', updated_at = now() WHERE id = ?`
)

// Activate implements application.Registrations.
func (r Users) Activate(ctx context.Context, id uuid.UUID) error {
	if err := r.DB.From(ctx).Exec(activateUser, id).Error; err != nil {
		return fmt.Errorf("activate user: %w", err)
	}
	return nil
}

// Reject implements application.Registrations.
func (r Users) Reject(ctx context.Context, id uuid.UUID) error {
	if err := r.DB.From(ctx).Exec(rejectUser, id).Error; err != nil {
		return fmt.Errorf("reject user: %w", err)
	}
	return nil
}
