package presentation

import (
	"context"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

// ListUsers handles auth:list-users.
func (s Server) ListUsers(ctx context.Context, req *authv1.ListUsersRequest) (*authv1.ListUsersResponse, error) {
	page, err := s.Listing.Execute(ctx, req.GetPageSize(), req.GetPageToken())
	if err != nil {
		return nil, toStatus(ctx, err)
	}
	users := make([]*authv1.PublicUser, len(page.Users))
	for i, user := range page.Users {
		users[i] = publicUser(user)
	}
	return &authv1.ListUsersResponse{Users: users, NextPageToken: page.NextPageToken}, nil
}
