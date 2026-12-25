package grpcserver_test

import (
	"context"
	"net"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"

	"distributed-systems/apps/auth-service/internal/platform/grpcserver"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

type traced struct {
	authv1.UnimplementedAuthServiceServer
	seen chan trace.TraceID
}

func (s traced) Signin(ctx context.Context, _ *authv1.SigninRequest) (*authv1.SigninResponse, error) {
	s.seen <- trace.SpanContextFromContext(ctx).TraceID()
	return &authv1.SigninResponse{}, nil
}

// The trace of a call has to reach the handler, so that what it sends can carry it on.
func TestHandlersSeeTheCallersTrace(t *testing.T) {
	listener := bufconn.Listen(1 << 16)
	server, seen := grpcserver.New(), make(chan trace.TraceID, 1)
	authv1.RegisterAuthServiceServer(server, traced{seen: seen})
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	conn, err := grpc.NewClient("passthrough:///buffer", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx := metadata.AppendToOutgoingContext(t.Context(),
		"traceparent", "00-ab000000000000000000000000000000-cd00000000000000-01")
	if _, err := authv1.NewAuthServiceClient(conn).Signin(ctx, &authv1.SigninRequest{}); err != nil {
		t.Fatal(err)
	}
	if got := <-seen; got != (trace.TraceID{0xab}) {
		t.Errorf("trace %s", got)
	}
}
