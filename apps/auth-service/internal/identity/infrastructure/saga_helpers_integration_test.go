//go:build integration

package infrastructure_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
	notificationv1 "distributed-systems/platform/libs/go/gen/notification/v1"
)

const (
	createContact = "notification:create-contact"
	deleteContact = "notification:delete-contact"
)

func completion(db *postgres.DB, listings application.Listings) application.CompleteSignup {
	return application.CompleteSignup{
		Tx: db, Inbox: infrastructure.Inbox{DB: db}, Sagas: infrastructure.Sagas{DB: db},
		Users: infrastructure.Users{DB: db}, Listings: listings, Events: infrastructure.EventOutbox{DB: db},
	}
}

func rejection(db *postgres.DB) application.RejectSignup {
	return application.RejectSignup{
		Tx: db, Inbox: infrastructure.Inbox{DB: db}, Sagas: infrastructure.Sagas{DB: db},
		Users: infrastructure.Users{DB: db}, Commands: infrastructure.Outbox{DB: db},
	}
}

func expiry(db *postgres.DB) application.ExpireSignups {
	return application.ExpireSignups{
		Tx: db, Sagas: infrastructure.Sagas{DB: db}, Users: infrastructure.Users{DB: db},
		Commands: infrastructure.Outbox{DB: db},
	}
}

func newMessageID(t *testing.T) uuid.UUID {
	t.Helper()
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func scalar(t *testing.T, db *postgres.DB, query string, args ...any) (value string) {
	t.Helper()
	if err := db.From(context.Background()).Raw(query, args...).Scan(&value).Error; err != nil {
		t.Fatal(err)
	}
	return value
}

func userStatus(t *testing.T, db *postgres.DB, id uuid.UUID) domain.Status {
	t.Helper()
	return domain.Status(scalar(t, db, "SELECT status FROM users WHERE id = ?", id))
}

// personalData is everything about a person that the users row holds.
func personalData(t *testing.T, db *postgres.DB, id uuid.UUID) string {
	t.Helper()
	return scalar(t, db, "SELECT name || email || password_hash FROM users WHERE id = ?", id)
}

func sagaStatus(t *testing.T, db *postgres.DB, id uuid.UUID) domain.SagaStatus {
	t.Helper()
	return domain.SagaStatus(scalar(t, db, "SELECT status FROM signup_sagas WHERE user_id = ?", id))
}

type command struct {
	ID      uuid.UUID
	Type    string
	Payload []byte
	Headers string
}

// commandsFor returns the outbox rows about a user, in the order they will be published.
func commandsFor(t *testing.T, db *postgres.DB, userID uuid.UUID) (rows []command) {
	t.Helper()
	err := db.From(t.Context()).Raw(`SELECT id, type, payload, headers FROM outbox
		WHERE position(convert_to(?, 'UTF8') IN payload) > 0 ORDER BY id`, userID.String()).Scan(&rows).Error
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func commandTypes(t *testing.T, db *postgres.DB, userID uuid.UUID) (types []string) {
	t.Helper()
	for _, row := range commandsFor(t, db, userID) {
		types = append(types, row.Type)
	}
	return types
}

func decodeCreate(t *testing.T, payload []byte) *notificationv1.CreateContactRequest {
	t.Helper()
	request := &notificationv1.CreateContactRequest{}
	if err := proto.Unmarshal(payload, request); err != nil {
		t.Fatal(err)
	}
	return request
}

// signUp registers a new pending user.
func signUp(t *testing.T, signup application.Signup, in application.SignupInput) uuid.UUID {
	t.Helper()
	result, _, err := signup.Execute(t.Context(), uuid.NewString(), in)
	if err != nil {
		t.Fatal(err)
	}
	return result.UserID
}
