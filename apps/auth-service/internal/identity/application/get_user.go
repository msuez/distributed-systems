package application

import (
	"context"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// GetUser looks up one public profile.
type GetUser struct{ Directory Directory }

// Execute returns domain.ErrUserNotFound for unknown and malformed ids.
func (g GetUser) Execute(ctx context.Context, userID string) (domain.PublicUser, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return domain.PublicUser{}, domain.ErrUserNotFound
	}
	return g.Directory.Find(ctx, id)
}
