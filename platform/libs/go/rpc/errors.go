package rpc

import (
	"context"
	"errors"

	"github.com/failsafe-go/failsafe-go/bulkhead"
	"github.com/failsafe-go/failsafe-go/circuitbreaker"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// toStatus gives callers one error type, whether the call failed remotely or was rejected locally.
func toStatus(err error, target string) error {
	switch {
	case errors.Is(err, circuitbreaker.ErrOpen):
		return status.Errorf(codes.Unavailable, "%s circuit is open", target)
	case errors.Is(err, bulkhead.ErrFull):
		return status.Errorf(codes.ResourceExhausted, "too many calls to %s", target)
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return status.FromContextError(err).Err()
	default:
		return err
	}
}
