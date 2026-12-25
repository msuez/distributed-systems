package application

import (
	"context"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// UserPage is a slice of the active users, newest first.
type UserPage struct {
	Users []domain.PublicUser
	// Next is the id to continue after. It is zero on the last page.
	Next uuid.UUID
}

// Directory reads public profiles.
type Directory interface {
	// ListActive returns up to limit active users that come after the id in newest-first order.
	// A zero id starts with the newest.
	ListActive(ctx context.Context, after uuid.UUID, limit int) (UserPage, error)
	// Find returns a user in any status, or domain.ErrUserNotFound.
	Find(ctx context.Context, id uuid.UUID) (domain.PublicUser, error)
}
