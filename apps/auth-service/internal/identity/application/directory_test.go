package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// directory records what it was asked for.
type directory struct {
	after uuid.UUID
	limit int
	finds int
	page  application.UserPage
}

func (d *directory) ListActive(_ context.Context, after uuid.UUID, limit int) (application.UserPage, error) {
	d.after, d.limit = after, limit
	return d.page, nil
}

func (d *directory) Find(_ context.Context, id uuid.UUID) (domain.PublicUser, error) {
	d.finds++
	return domain.PublicUser{ID: id}, nil
}

func TestListUsersBoundsThePageSize(t *testing.T) {
	for asked, want := range map[int32]int{0: 20, 1: 1, 50: 50, 51: 50, 1 << 30: 50} {
		source := &directory{}
		_, err := application.ListUsers{Directory: source}.Execute(t.Context(), asked, "")
		if err != nil || source.limit != want || source.after != uuid.Nil {
			t.Errorf("size %d: limit %d after %v, %v", asked, source.limit, source.after, err)
		}
	}
}

func TestListUsersContinuesFromItsToken(t *testing.T) {
	next := uuid.Must(uuid.NewV7())
	source := &directory{page: application.UserPage{Users: []domain.PublicUser{{ID: next}}, Next: next}}
	list := application.ListUsers{Directory: source}
	first, err := list.Execute(t.Context(), 1, "")
	if err != nil || len(first.Users) != 1 || first.NextPageToken == "" || len(first.NextPageToken) > 128 {
		t.Fatalf("got %+v, %v", first, err)
	}
	source.page = application.UserPage{}
	last, err := list.Execute(t.Context(), 1, first.NextPageToken)
	if err != nil || source.after != next || last.NextPageToken != "" {
		t.Errorf("after %v, token %q, %v", source.after, last.NextPageToken, err)
	}
}

func TestListUsersRefusesBadInput(t *testing.T) {
	list := application.ListUsers{Directory: &directory{}}
	// The last two decode to the zero id and to sixteen bytes with stray bits in the last character.
	for _, token := range []string{"!", "abc", uuid.NewString(), "AAAAAAAAAAAAAAAAAAAAAA", "AAAAAAAAAAAAAAAAAAAAAB"} {
		_, err := list.Execute(t.Context(), 1, token)
		var invalid domain.ValidationError
		if !errors.As(err, &invalid) {
			t.Errorf("token %q: got %v", token, err)
		}
	}
	var invalid domain.ValidationError
	if _, err := list.Execute(t.Context(), -1, ""); !errors.As(err, &invalid) {
		t.Errorf("negative size: got %v", err)
	}
}

func TestGetUserTreatsAMalformedIDAsUnknown(t *testing.T) {
	source := &directory{}
	get := application.GetUser{Directory: source}
	if _, err := get.Execute(t.Context(), "42"); !errors.Is(err, domain.ErrUserNotFound) || source.finds != 0 {
		t.Errorf("got %v after %d reads", err, source.finds)
	}
	id := uuid.New()
	if got, err := get.Execute(t.Context(), id.String()); err != nil || got.ID != id {
		t.Errorf("got %v, %v", got.ID, err)
	}
}
