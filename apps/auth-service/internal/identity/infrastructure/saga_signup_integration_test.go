//go:build integration

package infrastructure_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"

	"distributed-systems/apps/auth-service/internal/identity/application"
	"distributed-systems/apps/auth-service/internal/identity/domain"
	"distributed-systems/apps/auth-service/internal/identity/infrastructure"
)

func TestSignupWritesUserSagaAndCommand(t *testing.T) {
	db, signup := setup(t)
	in := input()
	ctx := trace.ContextWithSpanContext(t.Context(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{0xab}, SpanID: trace.SpanID{0xcd}, TraceFlags: trace.FlagsSampled,
	}))
	result, _, err := signup.Execute(ctx, uuid.NewString(), in)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != domain.StatusPending || userStatus(t, db, result.UserID) != domain.StatusPending {
		t.Errorf("status %q", result.Status)
	}
	if got := sagaStatus(t, db, result.UserID); got != domain.SagaStarted {
		t.Errorf("saga %q", got)
	}
	left := scalar(t, db, `SELECT CASE WHEN deadline_at BETWEEN now() + interval '50 seconds'
		AND now() + interval '61 seconds' THEN 'yes' ELSE deadline_at::text END FROM signup_sagas WHERE user_id = ?`,
		result.UserID)
	if left != "yes" {
		t.Errorf("deadline %q", left)
	}
	rows := commandsFor(t, db, result.UserID)
	if len(rows) != 1 || rows[0].Type != createContact || rows[0].ID.Version() != 7 {
		t.Fatalf("commands %+v", rows)
	}
	request := decodeCreate(t, rows[0].Payload)
	if request.GetUserId() != result.UserID.String() || request.GetName() != "Ada" || request.GetEmail() != in.Email {
		t.Error("the command does not describe the user")
	}
	want := `{"traceparent": "00-ab000000000000000000000000000000-cd00000000000000-01"}`
	if rows[0].Headers != want {
		t.Errorf("headers %s", rows[0].Headers)
	}
}

// failing does the real writes and then fails, so the transaction has something to undo.
type failing struct {
	application.Commands
	userID *uuid.UUID
}

func (f failing) CreateContact(ctx context.Context, user domain.User) error {
	*f.userID = user.ID
	if err := f.Commands.CreateContact(ctx, user); err != nil {
		return err
	}
	return errors.New("no space left")
}

func TestFailedSignupLeavesNothing(t *testing.T) {
	db, signup := setup(t)
	var id uuid.UUID
	signup.Commands = failing{infrastructure.Outbox{DB: db}, &id}
	in := input()
	if _, _, err := signup.Execute(t.Context(), uuid.NewString(), in); err == nil || id == uuid.Nil {
		t.Fatalf("err %v", err)
	}
	if users, saga, commands := countUsers(t, db, in.Email), sagaStatus(t, db, id), commandTypes(t, db, id); users != 0 ||
		saga != "" || commands != nil {
		t.Errorf("users %d, saga %q, commands %v", users, saga, commands)
	}
}

func TestReplayedSignupAddsNothing(t *testing.T) {
	db, signup := setup(t)
	in, key := input(), uuid.NewString()
	var id uuid.UUID
	for range 2 {
		result, _, err := signup.Execute(t.Context(), key, in)
		if err != nil {
			t.Fatal(err)
		}
		id = result.UserID
	}
	if got := commandTypes(t, db, id); !slices.Equal(got, []string{createContact}) {
		t.Errorf("commands %v", got)
	}
}

func TestSagasNotYetDueAreLeftAlone(t *testing.T) {
	db, signup := setup(t)
	signup.Deadline = time.Hour
	id := signUp(t, signup, input())
	if err := expiry(db).Execute(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := userStatus(t, db, id); got != domain.StatusPending {
		t.Errorf("status %q", got)
	}
}
