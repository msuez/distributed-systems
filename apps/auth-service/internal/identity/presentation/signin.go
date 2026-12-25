package presentation

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	"distributed-systems/apps/auth-service/internal/identity/application"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

// Signin handles auth:signin.
func (s Server) Signin(ctx context.Context, req *authv1.SigninRequest) (*authv1.SigninResponse, error) {
	token, err := s.Authentication.Execute(ctx, application.SigninInput{Email: req.GetEmail(), Password: req.GetPassword()})
	if err != nil {
		return nil, toStatus(ctx, err)
	}
	return &authv1.SigninResponse{AccessToken: token.Value, ExpiresAt: timestamppb.New(token.ExpiresAt)}, nil
}
