package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

// Transactor runs fn in one transaction, which the other ports find through the context.
type Transactor interface {
	InTx(ctx context.Context, fn func(context.Context) error) error
}

// Sagas stores the state of each registration.
type Sagas interface {
	// Start opens the saga of a new user, to be compensated if it outlasts timeout.
	Start(ctx context.Context, userID uuid.UUID, timeout time.Duration) error
	// Finish ends a saga that is still started. It reports false, and changes nothing, when the
	// saga has ended already or does not exist.
	Finish(ctx context.Context, userID uuid.UUID, status domain.SagaStatus) (bool, error)
	// Overdue returns up to limit users whose saga passed its deadline, the oldest first.
	Overdue(ctx context.Context, limit int) ([]uuid.UUID, error)
}

// Registrations ends the registration of a user, one way or the other.
type Registrations interface {
	Activate(ctx context.Context, userID uuid.UUID) error
	// Reject also erases the personal data, so nothing is kept of a registration that failed.
	Reject(ctx context.Context, userID uuid.UUID) error
}

// Commands asks other services to act. A command is sent only if the transaction commits.
type Commands interface {
	CreateContact(ctx context.Context, user domain.User) error
	DeleteContact(ctx context.Context, userID uuid.UUID) error
}

// Events tells other services what happened. An event is sent only if the transaction commits.
type Events interface {
	UserRegistered(ctx context.Context, userID uuid.UUID) error
}

// Inbox remembers the messages that have had their effect.
type Inbox interface {
	// Record reports false when the message was recorded before.
	Record(ctx context.Context, messageID uuid.UUID) (bool, error)
}
