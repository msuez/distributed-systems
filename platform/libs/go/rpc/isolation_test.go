package rpc_test

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	"distributed-systems/platform/libs/go/rpc"
)

// signinOutage fails Signin and answers every other method.
type signinOutage struct{ grpc.ClientConnInterface }

func (signinOutage) Invoke(_ context.Context, method string, _, _ any, _ ...grpc.CallOption) error {
	if method == authv1.AuthService_Signin_FullMethodName {
		return status.Error(codes.Unavailable, "boom")
	}
	return nil
}

func TestMethodsDoNotShareTheCircuit(t *testing.T) {
	c := rpc.NewClient(map[string]grpc.ClientConnInterface{"auth": signinOutage{}})
	signin := func() error {
		_, err := rpc.Request[*authv1.SigninResponse](t.Context(), c, "auth:signin", &authv1.SigninRequest{}, "")
		return err
	}
	for range 20 {
		_ = signin()
	}
	if got := status.Convert(signin()).Message(); got != "auth:signin circuit is open" {
		t.Fatalf("got %q, want an open circuit", got)
	}
	_, err := rpc.Request[*authv1.GetProfileResponse](t.Context(), c, "auth:get-profile", &authv1.GetProfileRequest{}, "")
	if err != nil {
		t.Fatalf("another method was cut off: %v", err)
	}
}
