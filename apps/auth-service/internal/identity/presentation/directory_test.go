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

type fakeList struct {
	size   int32
	token  string
	result application.ListUsersResult
	err    error
}

func (f *fakeList) Execute(_ context.Context, size int32, token string) (application.ListUsersResult, error) {
	f.size, f.token = size, token
	return f.result, f.err
}

type fakeLookup struct {
	user domain.PublicUser
	err  error
}

func (f fakeLookup) Execute(context.Context, string) (domain.PublicUser, error) { return f.user, f.err }

func TestListUsersTranslatesThePage(t *testing.T) {
	id := uuid.New()
	list := &fakeList{result: application.ListUsersResult{
		Users:         []domain.PublicUser{domain.NewPublicUser(id, domain.StatusActive, "Ada", time.Unix(100, 0))},
		NextPageToken: "next",
	}}
	res, err := presentation.Server{Listing: list}.ListUsers(t.Context(),
		&authv1.ListUsersRequest{PageSize: 7, PageToken: "token"})
	if err != nil || list.size != 7 || list.token != "token" || res.GetNextPageToken() != "next" || len(res.GetUsers()) != 1 {
		t.Fatalf("asked %d %q, got %v, %v", list.size, list.token, res, err)
	}
	user := res.GetUsers()[0]
	if user.GetUserId() != id.String() || user.GetName() != "Ada" ||
		user.GetStatus() != authv1.UserStatus_USER_STATUS_ACTIVE || user.GetCreatedAt().GetSeconds() != 100 {
		t.Errorf("user %v", user)
	}
}

func TestGetUserOmitsWhatIsNotPublic(t *testing.T) {
	user := domain.NewPublicUser(uuid.New(), domain.StatusRejected, "Ada", time.Unix(100, 0))
	res, err := presentation.Server{Lookup: fakeLookup{user: user}}.GetUser(t.Context(), &authv1.GetUserRequest{})
	got := res.GetUser()
	if err != nil || got.GetUserId() != user.ID.String() || got.GetStatus() != authv1.UserStatus_USER_STATUS_REJECTED ||
		got.GetName() != "" || got.GetCreatedAt() != nil {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestDirectoryErrorsBecomeCodes(t *testing.T) {
	server := presentation.Server{
		Lookup:  fakeLookup{err: domain.ErrUserNotFound},
		Listing: &fakeList{err: domain.ValidationError{Message: "bad token"}},
	}
	if _, err := server.GetUser(t.Context(), &authv1.GetUserRequest{}); status.Code(err) != codes.NotFound {
		t.Errorf("get user: %v", err)
	}
	if _, err := server.ListUsers(t.Context(), &authv1.ListUsersRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Errorf("list users: %v", err)
	}
}
