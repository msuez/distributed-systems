package rpc_test

import (
	"context"
	"net"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	"distributed-systems/platform/libs/go/rpc"
	"distributed-systems/platform/libs/go/telemetry/telemetrytest"
)

type unavailable struct{ grpc.ClientConnInterface }

func (unavailable) Invoke(context.Context, string, any, any, ...grpc.CallOption) error {
	return status.Error(codes.Unavailable, "away")
}

func TestTheStateOfEveryCircuitIsReported(t *testing.T) {
	recording := telemetrytest.Record(t)
	client := rpc.NewClient(map[string]grpc.ClientConnInterface{"auth": unavailable{}})
	if got := recording.Points(t, "ds.circuit.state"); got["target=auth:signin"] != 0 || len(got) < 2 {
		t.Fatalf("closed circuits %v", got)
	}
	for range 30 {
		_, _ = rpc.Request[*authv1.GetUserResponse](t.Context(), client, "auth:get-user", &authv1.GetUserRequest{}, "")
	}
	if got := recording.Points(t, "ds.circuit.state"); got["target=auth:get-user"] != 2 || got["target=auth:signin"] != 0 {
		t.Errorf("after failures %v", got)
	}
}

type traced struct {
	authv1.UnimplementedAuthServiceServer
	seen chan string
}

func (s traced) Signin(ctx context.Context, _ *authv1.SigninRequest) (*authv1.SigninResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	s.seen <- append(md.Get("traceparent"), "")[0]
	return &authv1.SigninResponse{}, nil
}

// The process may set no global propagator, and the trace still has to travel.
func TestDialledConnectionsCarryTheTrace(t *testing.T) {
	telemetrytest.Record(t)
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server, seen := grpc.NewServer(), make(chan string, 1)
	authv1.RegisterAuthServiceServer(server, traced{seen: seen})
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator())
	conn, err := rpc.Dial(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx, span := otel.Tracer("test").Start(t.Context(), "request")
	defer span.End()
	if _, err := authv1.NewAuthServiceClient(conn).Signin(ctx, &authv1.SigninRequest{}); err != nil {
		t.Fatal(err)
	}
	parsed := <-seen
	if want := span.SpanContext().TraceID().String(); len(parsed) < 35 || parsed[3:35] != want {
		t.Errorf("traceparent %q, want trace %s", parsed, want)
	}
}
