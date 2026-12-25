package presentation

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// toStatus maps known errors to codes. Anything else is logged and hidden from the caller.
func toStatus(ctx context.Context, err error) error {
	var invalid domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		return status.Error(codes.InvalidArgument, invalid.Message)
	case errors.Is(err, domain.ErrUserNotFound):
		return status.Error(codes.NotFound, domain.ErrUserNotFound.Error())
	case errors.Is(err, domain.ErrRescueTokenInvalid):
		return status.Error(codes.NotFound, domain.ErrRescueTokenInvalid.Error())
	case errors.Is(err, domain.ErrEmailTaken):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, domain.ErrUnauthenticated):
		return status.Error(codes.Unauthenticated, domain.ErrUnauthenticated.Error())
	case errors.Is(err, application.ErrKeyReused):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, application.ErrInProgress):
		return status.Error(codes.Aborted, err.Error())
	case ctx.Err() != nil:
		return status.FromContextError(ctx.Err()).Err()
	case errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(context.DeadlineExceeded).Err()
	case errors.Is(err, application.ErrUnavailable):
		slog.WarnContext(ctx, "dependency unavailable", "error", err)
		return status.Error(codes.Unavailable, application.ErrUnavailable.Error())
	}
	slog.ErrorContext(ctx, "request failed", "error", err)
	return status.Error(codes.Internal, "internal error")
}
