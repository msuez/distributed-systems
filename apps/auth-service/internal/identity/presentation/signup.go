package presentation

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	"distributed-systems/platform/libs/go/rpc"
)

var statuses = map[domain.Status]authv1.UserStatus{
	domain.StatusPending:  authv1.UserStatus_USER_STATUS_PENDING,
	domain.StatusActive:   authv1.UserStatus_USER_STATUS_ACTIVE,
	domain.StatusRejected: authv1.UserStatus_USER_STATUS_REJECTED,
}

// Signup handles auth:signup.
func (s Server) Signup(ctx context.Context, req *authv1.SignupRequest) (*authv1.SignupResponse, error) {
	keys := metadata.ValueFromIncomingContext(ctx, rpc.IdempotencyKeyHeader)
	if len(keys) == 0 || keys[0] == "" {
		return nil, status.Error(codes.InvalidArgument, "idempotency key is required")
	}
	result, replayed, err := s.Signups.Execute(ctx, keys[0], application.SignupInput{
		Name: req.GetName(), Email: req.GetEmail(), Password: req.GetPassword(),
	})
	if err != nil {
		return nil, toStatus(ctx, err)
	}
	return &authv1.SignupResponse{
		UserId: result.UserID.String(), Status: statuses[result.Status], Replayed: replayed,
	}, nil
}
