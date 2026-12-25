package presentation_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/presentation"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

type fakeSignin struct {
	in  application.SigninInput
	err error
}

func (f *fakeSignin) Execute(_ context.Context, in application.SigninInput) (application.AccessToken, error) {
	f.in = in
	return application.AccessToken{Value: "token", ExpiresAt: time.Unix(3600, 0)}, f.err
}

type fakeProfile struct {
	user    domain.User
	id      string
	version int32
	err     error
}

func (f *fakeProfile) Execute(_ context.Context, id string, version int32) (domain.User, error) {
	f.id, f.version = id, version
	return f.user, f.err
}

func TestSigninTranslatesTokenAndExpiry(t *testing.T) {
	fake := &fakeSignin{}
	req := &authv1.SigninRequest{Email: "ada@example.com", Password: "correct horse"}
	res, err := presentation.Server{Authentication: fake}.Signin(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if res.GetAccessToken() != "token" || res.GetExpiresAt().GetSeconds() != 3600 {
		t.Errorf("response %v", res)
	}
	if fake.in != (application.SigninInput{Email: "ada@example.com", Password: "correct horse"}) {
		t.Error("credentials were not passed on")
	}
}

func TestGetProfileTranslatesTheUser(t *testing.T) {
	user := domain.User{
		ID: uuid.New(), Name: "Ada", Email: "ada@example.com", PasswordHash: "secret",
		Status: domain.StatusActive, CreatedAt: time.Unix(60, 0),
	}
	fake := &fakeProfile{user: user}
	res, err := presentation.Server{Profiles: fake}.GetProfile(t.Context(),
		&authv1.GetProfileRequest{UserId: "id", SessionVersion: 3})
	if err != nil {
		t.Fatal(err)
	}
	if res.GetUserId() != user.ID.String() || res.GetName() != "Ada" || res.GetEmail() != user.Email ||
		res.GetStatus() != authv1.UserStatus_USER_STATUS_ACTIVE || res.GetCreatedAt().GetSeconds() != 60 {
		t.Errorf("response %v", res)
	}
	if fake.id != "id" || fake.version != 3 {
		t.Errorf("asked for %q at %d", fake.id, fake.version)
	}
}

func TestSessionCallsReportUnauthenticated(t *testing.T) {
	cause := domain.ErrUnauthenticated
	_, signinErr := presentation.Server{Authentication: &fakeSignin{err: cause}}.Signin(t.Context(), &authv1.SigninRequest{})
	_, profileErr := presentation.Server{Profiles: &fakeProfile{err: cause}}.GetProfile(t.Context(), &authv1.GetProfileRequest{})
	for _, err := range []error{signinErr, profileErr} {
		if status.Code(err) != codes.Unauthenticated || status.Convert(err).Message() != "authentication failed" {
			t.Errorf("got %v", err)
		}
	}
}
