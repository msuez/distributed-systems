package domain

import (
	"time"

	"github.com/google/uuid"
)

// PublicUser is what anyone may know about a user. It has no email and no credential.
type PublicUser struct {
	ID        uuid.UUID
	Status    Status
	Name      string
	CreatedAt time.Time
}

// NewPublicUser builds the public profile. Only an active user shows a name and a date, so the
// rest never leaves the store.
func NewPublicUser(id uuid.UUID, status Status, name string, createdAt time.Time) PublicUser {
	if status != StatusActive {
		return PublicUser{ID: id, Status: status}
	}
	return PublicUser{ID: id, Status: status, Name: name, CreatedAt: createdAt}
}
