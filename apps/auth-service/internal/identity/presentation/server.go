// Package presentation exposes the identity use cases over gRPC.
package presentation

import (
	"context"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

type signupUseCase interface {
	Execute(ctx context.Context, key string, in application.SignupInput) (application.SignupResult, bool, error)
}

type signinUseCase interface {
	Execute(ctx context.Context, in application.SigninInput) (application.AccessToken, error)
}

type getProfileUseCase interface {
	Execute(ctx context.Context, userID string, sessionVersion int32) (domain.User, error)
}

// Server implements AuthService.
type Server struct {
	authv1.UnimplementedAuthServiceServer
	Signups        signupUseCase
	Authentication signinUseCase
	Profiles       getProfileUseCase
}
