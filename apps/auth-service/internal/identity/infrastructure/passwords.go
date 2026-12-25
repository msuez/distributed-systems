package infrastructure

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// The hash and the session version change together, so a sign-in reads both old or both new.
//
//nolint:gosec // SQL, not a credential
const changePassword = `UPDATE users SET password_hash = ?, session_version = session_version + 1, updated_at = now() WHERE id = ?`

// ChangePassword implements application.PasswordChanger.
func (r Users) ChangePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	if err := r.DB.From(ctx).Exec(changePassword, passwordHash, userID).Error; err != nil {
		return fmt.Errorf("change password: %w", err)
	}
	return nil
}
