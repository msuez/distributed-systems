package application

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// RecoveryRequests is the queue of users waiting for a rescue link.
type RecoveryRequests interface {
	// Add queues the active user with this email, and does nothing when there is none.
	Add(ctx context.Context, email string) error
}

// RecoveryRequest is a queued request that was just taken off the queue.
type RecoveryRequest struct {
	UserID uuid.UUID
	// Due is false when no link has to be sent: the request is too old, the user is no longer
	// active or got one too recently.
	Due bool
}

// RecoveryQueue hands the queued requests to one worker at a time.
type RecoveryQueue interface {
	// Take removes the oldest request and locks its user for the rest of the transaction. It
	// reports false when there is none, or another worker is busy.
	Take(ctx context.Context) (RecoveryRequest, bool, error)
}

// RescueTokenIssuer stores new tokens.
type RescueTokenIssuer interface {
	// Issue stores the hash of a new token and returns when it expires. The older ones keep working:
	// anyone can ask for a link, so a new one must not take the last one away from its owner.
	Issue(ctx context.Context, userID uuid.UUID, hash []byte, lifetime time.Duration) (time.Time, error)
}

// RecoveryMailer has the link emailed. It fails only when the email will certainly not be sent, since
// another try sends another link.
type RecoveryMailer interface {
	SendRecovery(ctx context.Context, userID uuid.UUID, token string, expiresAt time.Time) error
}

// RescueTokenRedeemer spends tokens.
type RescueTokenRedeemer interface {
	// Usable is a cheap look that locks nothing.
	Usable(ctx context.Context, hash []byte) (bool, error)
	// Redeem locks the user and the token until the transaction ends, revokes every open token of
	// the user and returns whose it was. It returns domain.ErrRescueTokenInvalid.
	Redeem(ctx context.Context, hash []byte) (uuid.UUID, error)
}

// PasswordChanger replaces a password, which ends every session of the user.
type PasswordChanger interface {
	ChangePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error
}

// RecoveryCanceller forgets the links a user still waits for.
type RecoveryCanceller interface {
	Cancel(ctx context.Context, userID uuid.UUID) error
}
