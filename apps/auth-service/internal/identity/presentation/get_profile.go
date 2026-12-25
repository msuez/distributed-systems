package presentation

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

// GetProfile handles auth:get-profile.
func (s Server) GetProfile(ctx context.Context, req *authv1.GetProfileRequest) (*authv1.GetProfileResponse, error) {
	user, err := s.Profiles.Execute(ctx, req.GetUserId(), req.GetSessionVersion())
	if err != nil {
		return nil, toStatus(ctx, err)
	}
	return &authv1.GetProfileResponse{
		UserId: user.ID.String(), Name: user.Name, Email: user.Email,
		Status: statuses[user.Status], CreatedAt: timestamppb.New(user.CreatedAt),
	}, nil
}
