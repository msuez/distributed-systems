// Package grpcserver builds the traced and logged gRPC server.
package grpcserver

import (
	"context"
	"log/slog"
	"runtime/debug"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// New returns a server that logs the outcome of each call, never its content.
func New() *grpc.Server {
	return grpc.NewServer(
		// The propagator is named here because the process sets no global one.
		grpc.StatsHandler(otelgrpc.NewServerHandler(otelgrpc.WithPropagators(propagation.TraceContext{}))),
		grpc.ChainUnaryInterceptor(logCalls, recoverPanics),
	)
}

func logCalls(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	start := time.Now()
	res, err := next(ctx, req)
	slog.InfoContext(ctx, "rpc handled",
		"method", info.FullMethod, "code", status.Code(err).String(), "duration_ms", time.Since(start).Milliseconds())
	return res, err
}

// recoverPanics keeps one faulty call from ending the process and every other call with it.
func recoverPanics(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (res any, err error) {
	defer func() {
		if cause := recover(); cause != nil {
			slog.ErrorContext(ctx, "handler panicked", "method", info.FullMethod, "cause", cause, "stack", string(debug.Stack()))
			res, err = nil, status.Error(codes.Internal, "internal error")
		}
	}()
	return next(ctx, req)
}
