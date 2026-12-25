package presentation_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/presentation"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

type fakeSignup struct {
	key    string
	result application.SignupResult
	err    error
}

func (f *fakeSignup) Execute(_ context.Context, key string, _ application.SignupInput) (application.SignupResult, bool, error) {
	f.key = key
	return f.result, f.err == nil, f.err
}

func withKey(t *testing.T) context.Context {
	return metadata.NewIncomingContext(t.Context(), metadata.Pairs("idempotency-key", "k1"))
}

func TestSignupTranslatesResult(t *testing.T) {
	fake := &fakeSignup{result: application.SignupResult{Status: domain.StatusActive}}
	res, err := presentation.Server{Signups: fake}.Signup(withKey(t), &authv1.SignupRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if fake.key != "k1" || !res.GetReplayed() || res.GetStatus() != authv1.UserStatus_USER_STATUS_ACTIVE {
		t.Errorf("key %q, response %v", fake.key, res)
	}
}

func TestSignupRequiresKey(t *testing.T) {
	_, err := presentation.Server{Signups: &fakeSignup{}}.Signup(t.Context(), &authv1.SignupRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("got %v", err)
	}
}

func TestSignupTranslatesErrors(t *testing.T) {
	for want, cause := range map[codes.Code]error{
		codes.InvalidArgument:    domain.ValidationError{Message: "bad"},
		codes.AlreadyExists:      domain.ErrEmailTaken,
		codes.FailedPrecondition: application.ErrKeyReused,
		codes.Aborted:            application.ErrInProgress,
		codes.Unavailable:        fmt.Errorf("insert: %w", application.ErrUnavailable),
		codes.DeadlineExceeded:   context.DeadlineExceeded,
		codes.Internal:           errors.New("secret detail"),
		codes.Unauthenticated:    fmt.Errorf("signin: %w", domain.ErrUnauthenticated),
	} {
		_, err := presentation.Server{Signups: &fakeSignup{err: cause}}.Signup(withKey(t), &authv1.SignupRequest{})
		if status.Code(err) != want {
			t.Errorf("%v became %v, want %v", cause, err, want)
		}
		if want == codes.Internal && status.Convert(err).Message() != "internal error" {
			t.Errorf("internal detail leaked: %v", err)
		}
	}
}
