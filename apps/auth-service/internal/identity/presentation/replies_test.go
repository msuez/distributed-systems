package presentation_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"distributed-systems/apps/auth-service/internal/identity/presentation"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

type fakeReply struct{ calls []string }

func (f *fakeReply) Execute(_ context.Context, id uuid.UUID, userID string) error {
	f.calls = append(f.calls, id.String()+" "+userID)
	return nil
}

func TestRepliesReachTheirUseCases(t *testing.T) {
	completion, rejection := &fakeReply{}, &fakeReply{}
	handlers := presentation.Replies{Completion: completion, Rejection: rejection}.Handlers()
	id := uuid.New()
	for key, body := range map[string]proto.Message{
		"auth:contact-created":  &authv1.ContactCreatedRequest{UserId: "created"},
		"auth:contact-rejected": &authv1.ContactRejectedRequest{UserId: "rejected"},
	} {
		handle, ok := handlers[key]
		if !ok {
			t.Fatalf("no handler for %s", key)
		}
		if err := handle(t.Context(), id, body); err != nil {
			t.Fatal(err)
		}
	}
	if len(completion.calls) != 1 || completion.calls[0] != id.String()+" created" ||
		len(rejection.calls) != 1 || rejection.calls[0] != id.String()+" rejected" {
		t.Errorf("completion %v, rejection %v", completion.calls, rejection.calls)
	}
}
