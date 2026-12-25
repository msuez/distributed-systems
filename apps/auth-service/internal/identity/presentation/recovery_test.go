package presentation_test

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/presentation"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	"distributed-systems/platform/libs/go/rpc"
)

type fakeRecovery struct {
	err        error
	key, email string
}

func (f *fakeRecovery) Execute(_ context.Context, key, email string) (bool, error) {
	f.key, f.email = key, email
	return true, f.err
}

type fakeReset struct {
	err error
	in  application.ResetPasswordInput
}

func (f *fakeReset) Execute(_ context.Context, _ string, in application.ResetPasswordInput) (bool, error) {
	f.in = in
	return true, f.err
}

func keyed(t *testing.T, key string) context.Context {
	return metadata.NewIncomingContext(t.Context(), metadata.Pairs(rpc.IdempotencyKeyHeader, key))
}

func TestRecoveryCallsPassTheirInputAndReplay(t *testing.T) {
	recovery, reset := &fakeRecovery{}, &fakeReset{}
	server := presentation.Server{Recovery: recovery, Reset: reset}
	requested, err := server.RequestRecovery(keyed(t, "k1"), &authv1.RequestRecoveryRequest{Email: "a@b.c"})
	if err != nil || !requested.GetReplayed() || recovery.key != "k1" || recovery.email != "a@b.c" {
		t.Errorf("request: %v, %v", requested, err)
	}
	done, err := server.ResetPassword(keyed(t, "k2"), &authv1.ResetPasswordRequest{RescueToken: "t", NewPassword: "p"})
	if err != nil || !done.GetReplayed() || reset.in != (application.ResetPasswordInput{Token: "t", Password: "p"}) {
		t.Errorf("reset: %v, %v", done, err)
	}
}

func TestRecoveryCallsNeedAKey(t *testing.T) {
	server := presentation.Server{Recovery: &fakeRecovery{}, Reset: &fakeReset{}}
	_, requested := server.RequestRecovery(t.Context(), &authv1.RequestRecoveryRequest{})
	_, reset := server.ResetPassword(keyed(t, ""), &authv1.ResetPasswordRequest{})
	for _, err := range []error{requested, reset} {
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("got %v", err)
		}
	}
}

func TestABadRescueTokenIsNotFound(t *testing.T) {
	server := presentation.Server{Reset: &fakeReset{err: domain.ErrRescueTokenInvalid}}
	_, err := server.ResetPassword(keyed(t, "k"), &authv1.ResetPasswordRequest{})
	if status.Code(err) != codes.NotFound || status.Convert(err).Message() != domain.ErrRescueTokenInvalid.Error() {
		t.Errorf("got %v", err)
	}
}
