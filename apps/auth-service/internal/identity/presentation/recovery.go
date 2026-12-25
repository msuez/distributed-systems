package presentation

import (
	"context"

	"distributed-systems/apps/auth-service/internal/identity/application"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

// RequestRecovery handles auth:request-recovery.
func (s Server) RequestRecovery(ctx context.Context, req *authv1.RequestRecoveryRequest) (*authv1.RequestRecoveryResponse, error) {
	key, err := idempotencyKey(ctx)
	if err != nil {
		return nil, err
	}
	replayed, err := s.Recovery.Execute(ctx, key, req.GetEmail())
	if err != nil {
		return nil, toStatus(ctx, err)
	}
	return &authv1.RequestRecoveryResponse{Replayed: replayed}, nil
}

// ResetPassword handles auth:reset-password.
func (s Server) ResetPassword(ctx context.Context, req *authv1.ResetPasswordRequest) (*authv1.ResetPasswordResponse, error) {
	key, err := idempotencyKey(ctx)
	if err != nil {
		return nil, err
	}
	replayed, err := s.Reset.Execute(ctx, key, application.ResetPasswordInput{
		Token: req.GetRescueToken(), Password: req.GetNewPassword(),
	})
	if err != nil {
		return nil, toStatus(ctx, err)
	}
	return &authv1.ResetPasswordResponse{Replayed: replayed}, nil
}
