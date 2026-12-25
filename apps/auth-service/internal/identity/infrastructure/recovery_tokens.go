package infrastructure

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

// GORM spreads a byte slice that follows a parenthesis into one value per byte, so the hash is
// not the first value.
//
//nolint:gosec // SQL, not a credential
const addToken = `INSERT INTO recovery_tokens (user_id, token_hash, expires_at)
VALUES (?, ?, now() + make_interval(secs => ?)) RETURNING expires_at`

// RescueTokens stores the hashes of the rescue tokens.
type RescueTokens struct{ DB *postgres.DB }

// Issue implements application.RescueTokenIssuer.
func (r RescueTokens) Issue(ctx context.Context, userID uuid.UUID, hash []byte, lifetime time.Duration) (time.Time, error) {
	var expiresAt time.Time
	if err := r.DB.From(ctx).Raw(addToken, userID, hash, lifetime.Seconds()).Row().Scan(&expiresAt); err != nil {
		return time.Time{}, fmt.Errorf("store rescue token: %w", err)
	}
	return expiresAt, nil
}

// RemoveExpired deletes tokens that no longer work.
func (r RescueTokens) RemoveExpired(ctx context.Context) error {
	return r.DB.From(ctx).Exec("DELETE FROM recovery_tokens WHERE expires_at < now()").Error
}
