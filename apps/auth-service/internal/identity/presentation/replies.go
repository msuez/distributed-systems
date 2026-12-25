package presentation

import (
	"context"

	"github.com/google/uuid"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	"distributed-systems/platform/libs/go/messaging"
)

type replyUseCase interface {
	Execute(ctx context.Context, messageID uuid.UUID, userID string) error
}

// Replies turns the commands other services answer with into use cases.
type Replies struct {
	Completion replyUseCase
	Rejection  replyUseCase
}

// Handlers returns one handler per command this service consumes.
func (r Replies) Handlers() map[string]messaging.Handler {
	return map[string]messaging.Handler{
		"auth:contact-created": messaging.Typed(
			func(ctx context.Context, id uuid.UUID, req *authv1.ContactCreatedRequest) error {
				return r.Completion.Execute(ctx, id, req.GetUserId())
			}),
		"auth:contact-rejected": messaging.Typed(
			func(ctx context.Context, id uuid.UUID, req *authv1.ContactRejectedRequest) error {
				return r.Rejection.Execute(ctx, id, req.GetUserId())
			}),
	}
}
