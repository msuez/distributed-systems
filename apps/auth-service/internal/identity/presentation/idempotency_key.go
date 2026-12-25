package presentation

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"distributed-systems/platform/libs/go/rpc"
)

// idempotencyKey returns the key a keyed method must be called with, or the status to answer.
func idempotencyKey(ctx context.Context) (string, error) {
	keys := metadata.ValueFromIncomingContext(ctx, rpc.IdempotencyKeyHeader)
	if len(keys) == 0 || keys[0] == "" {
		return "", status.Error(codes.InvalidArgument, "idempotency key is required")
	}
	return keys[0], nil
}
