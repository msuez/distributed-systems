// Package rpc calls other services by "<service>:<action>" key over gRPC.
package rpc

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// IdempotencyKeyHeader is the metadata entry that carries the caller's idempotency key.
const IdempotencyKeyHeader = "idempotency-key"

// Client holds one connection per target service and one resilience policy per method.
type Client struct {
	conns    map[string]grpc.ClientConnInterface
	policies map[string]*policy
}

// NewClient returns a client for the given connections, keyed by service name.
func NewClient(conns map[string]grpc.ClientConnInterface) *Client {
	policies := make(map[string]*policy, len(methods))
	for key := range methods {
		policies[key] = newPolicy()
	}
	observeCircuits(policies)
	return &Client{conns: conns, policies: policies}
}

// Request calls key with body. Methods that change state require an idempotency key; reads pass "".
func Request[Res proto.Message](ctx context.Context, c *Client, key string, body proto.Message, idempotencyKey string) (Res, error) {
	var none Res
	name, method, err := lookup(key)
	if err != nil {
		return none, err
	}
	conn, ok := c.conns[name]
	if !ok {
		return none, status.Errorf(codes.Unimplemented, "no connection to %s", name)
	}
	level := idempotencyLevel(method)
	if level == descriptorpb.MethodOptions_IDEMPOTENT && idempotencyKey == "" {
		return none, status.Errorf(codes.InvalidArgument, "%s needs an idempotency key", key)
	}
	if idempotencyKey != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, IdempotencyKeyHeader, idempotencyKey)
	}
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	var res Res
	retryable := level != descriptorpb.MethodOptions_IDEMPOTENCY_UNKNOWN
	err = c.policies[key].executor(retryable).WithContext(ctx).Run(func() error {
		attemptCtx, cancel := context.WithTimeout(ctx, attemptTimeout)
		defer cancel()
		res = none.ProtoReflect().New().Interface().(Res)
		return conn.Invoke(attemptCtx, fullName(method), body, res)
	})
	if err != nil {
		return none, toStatus(err, key)
	}
	return res, nil
}

func idempotencyLevel(m protoreflect.MethodDescriptor) descriptorpb.MethodOptions_IdempotencyLevel {
	return m.Options().(*descriptorpb.MethodOptions).GetIdempotencyLevel()
}
