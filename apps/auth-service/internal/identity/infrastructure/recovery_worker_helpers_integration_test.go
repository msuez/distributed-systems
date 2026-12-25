//go:build integration

package infrastructure_test

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
	"distributed-systems/apps/auth-service/internal/platform/postgres"
	notificationv1 "distributed-systems/platform/libs/go/gen/notification/v1"
)

func sendRecovery(db *postgres.DB, broker infrastructure.Requester) application.SendRecovery {
	return application.SendRecovery{
		Tx: db, Queue: infrastructure.RecoveryRequests{DB: db},
		Tokens: infrastructure.RescueTokens{DB: db}, Mailer: infrastructure.RecoverySender{Requester: broker},
	}
}

func exec(t *testing.T, db *postgres.DB, query string, args ...any) {
	t.Helper()
	if err := db.From(t.Context()).Exec(query, args...).Error; err != nil {
		t.Fatal(err)
	}
}

// queueFor leaves one request in the queue, for a new active user.
func queueFor(t *testing.T, db *postgres.DB, signup application.Signup) account {
	t.Helper()
	exec(t, db, "DELETE FROM recovery_requests")
	user := newAccount(t, db, signup, "active")
	ask(t, db, user)
	return user
}

func ask(t *testing.T, db *postgres.DB, user account) {
	t.Helper()
	if err := (infrastructure.RecoveryRequests{DB: db}).Add(t.Context(), user.email); err != nil {
		t.Fatal(err)
	}
}

// deliver handles one request, which has to be there.
func deliver(t *testing.T, db *postgres.DB, broker *recorder) {
	t.Helper()
	found, err := sendRecovery(db, broker).Execute(t.Context())
	if err != nil || !found {
		t.Fatalf("found=%v err=%v", found, err)
	}
}

func command0(t *testing.T, m sent) *notificationv1.SendRecoveryRequest {
	t.Helper()
	request := &notificationv1.SendRecoveryRequest{}
	if err := proto.Unmarshal(m.body, request); err != nil {
		t.Fatal(err)
	}
	return request
}

// sendLink issues a link to a new user and returns its token.
func sendLink(t *testing.T, db *postgres.DB, signup application.Signup) (account, string) {
	t.Helper()
	user, broker := queueFor(t, db, signup), &recorder{}
	deliver(t, db, broker)
	if len(broker.sent) != 1 {
		t.Fatalf("sent %d commands, want 1", len(broker.sent))
	}
	return user, command0(t, broker.sent[0]).GetRescueToken()
}
