package application

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// GetProfile returns the user a verified access token belongs to.
type GetProfile struct{ Users Accounts }

// Execute returns domain.ErrUnauthenticated when the session is no longer valid.
func (g GetProfile) Execute(ctx context.Context, userID string, sessionVersion int32) (domain.User, error) {
	id, err := uuid.Parse(userID)
	if err != nil {
		return domain.User{}, domain.ErrUnauthenticated
	}
	user, err := g.Users.FindByID(ctx, id)
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.User{}, domain.ErrUnauthenticated
	}
	if err != nil {
		return domain.User{}, err
	}
	if user.Status != domain.StatusActive || user.SessionVersion != sessionVersion {
		return domain.User{}, domain.ErrUnauthenticated
	}
	return user, nil
}
