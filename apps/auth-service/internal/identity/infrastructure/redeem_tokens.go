package infrastructure

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

//nolint:gosec // SQL over the token table, not credentials
const (
	usableToken = `SELECT EXISTS (SELECT 1 FROM recovery_tokens t JOIN users u ON u.id = t.user_id
WHERE t.token_hash = ? AND t.used_at IS NULL AND t.expires_at > now() AND u.status = 'active')`
	tokenOwner = `SELECT user_id FROM recovery_tokens WHERE token_hash = ?`
	lockToken  = `SELECT user_id FROM recovery_tokens WHERE token_hash = ? AND used_at IS NULL AND expires_at > now() FOR UPDATE`

	revokeTokens = `UPDATE recovery_tokens SET used_at = now() WHERE user_id = ? AND used_at IS NULL`
)

// Usable implements application.RescueTokenRedeemer.
func (r RescueTokens) Usable(ctx context.Context, hash []byte) (usable bool, err error) {
	err = r.DB.From(ctx).Raw(usableToken, hash).Scan(&usable).Error
	if postgres.IsUnavailable(err) {
		return false, fmt.Errorf("%w: %w", application.ErrUnavailable, err)
	}
	if err != nil {
		return false, fmt.Errorf("look up rescue token: %w", err)
	}
	return usable, nil
}

// Redeem implements application.RescueTokenRedeemer. The user is locked before the token, as the
// recovery worker does, so the two never wait for each other in a circle.
func (r RescueTokens) Redeem(ctx context.Context, hash []byte) (uuid.UUID, error) {
	tx := r.DB.From(ctx)
	var found struct{ UserID uuid.UUID }
	var active bool
	owner := tx.Raw(tokenOwner, hash).Scan(&found)
	if owner.Error != nil || owner.RowsAffected == 0 {
		return uuid.Nil, invalidOr(owner.Error)
	}
	if err := tx.Raw(lockUser, found.UserID).Scan(&active).Error; err != nil || !active {
		return uuid.Nil, invalidOr(err)
	}
	// Read again under the lock: another reset may have revoked it meanwhile.
	token := tx.Raw(lockToken, hash).Scan(&found)
	if token.Error != nil || token.RowsAffected == 0 {
		return uuid.Nil, invalidOr(token.Error)
	}
	if err := tx.Exec(revokeTokens, found.UserID).Error; err != nil {
		return uuid.Nil, fmt.Errorf("revoke rescue tokens: %w", err)
	}
	return found.UserID, nil
}

// invalidOr returns the failure of a query, or says the token does not work when there was none.
func invalidOr(err error) error {
	if err != nil {
		return fmt.Errorf("redeem rescue token: %w", err)
	}
	return domain.ErrRescueTokenInvalid
}
