// Package presentation exposes the identity use cases over gRPC.
package presentation

import (
	"context"

	"distributed-systems/apps/auth-service/internal/identity/application"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

type signupUseCase interface {
	Execute(ctx context.Context, key string, in application.SignupInput) (application.SignupResult, bool, error)
}

// Server implements AuthService.
type Server struct {
	authv1.UnimplementedAuthServiceServer
	Signups signupUseCase
}
