package domain_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

func TestOnlyActiveUsersShowNameAndDate(t *testing.T) {
	id, created := uuid.New(), time.Unix(100, 0)
	active := domain.NewPublicUser(id, domain.StatusActive, "Ada", created)
	if active != (domain.PublicUser{ID: id, Status: domain.StatusActive, Name: "Ada", CreatedAt: created}) {
		t.Errorf("active: %+v", active)
	}
	for _, status := range []domain.Status{domain.StatusPending, domain.StatusRejected} {
		if got := domain.NewPublicUser(id, status, "Ada", created); got != (domain.PublicUser{ID: id, Status: status}) {
			t.Errorf("%s: %+v", status, got)
		}
	}
}
