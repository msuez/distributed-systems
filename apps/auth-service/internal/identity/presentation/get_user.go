package presentation

import (
	"context"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

// GetUser handles auth:get-user.
func (s Server) GetUser(ctx context.Context, req *authv1.GetUserRequest) (*authv1.GetUserResponse, error) {
	user, err := s.Lookup.Execute(ctx, req.GetUserId())
	if err != nil {
		return nil, toStatus(ctx, err)
	}
	return &authv1.GetUserResponse{User: publicUser(user)}, nil
}
