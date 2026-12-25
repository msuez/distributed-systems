package presentation

import (
	"context"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

var statuses = map[domain.Status]authv1.UserStatus{
	domain.StatusPending:  authv1.UserStatus_USER_STATUS_PENDING,
	domain.StatusActive:   authv1.UserStatus_USER_STATUS_ACTIVE,
	domain.StatusRejected: authv1.UserStatus_USER_STATUS_REJECTED,
}

// Signup handles auth:signup.
func (s Server) Signup(ctx context.Context, req *authv1.SignupRequest) (*authv1.SignupResponse, error) {
	key, err := idempotencyKey(ctx)
	if err != nil {
		return nil, err
	}
	result, replayed, err := s.Signups.Execute(ctx, key, application.SignupInput{
		Name: req.GetName(), Email: req.GetEmail(), Password: req.GetPassword(),
	})
	if err != nil {
		return nil, toStatus(ctx, err)
	}
	return &authv1.SignupResponse{
		UserId: result.UserID.String(), Status: statuses[result.Status], Replayed: replayed,
	}, nil
}
