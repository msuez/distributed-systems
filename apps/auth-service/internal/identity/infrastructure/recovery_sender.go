package infrastructure

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	notificationv1 "distributed-systems/platform/libs/go/gen/notification/v1"
	"distributed-systems/platform/libs/go/messaging"
)

const sendRecoveryCommand = "notification:send-recovery"

// RecoverySender asks notification-service to email the link. It publishes directly, not through
// the outbox, because the token must not be stored.
type RecoverySender struct{ Requester Requester }

// SendRecovery implements application.RecoveryMailer.
func (s RecoverySender) SendRecovery(ctx context.Context, userID uuid.UUID, token string, expiresAt time.Time) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	err = s.Requester.AsyncRequest(ctx, sendRecoveryCommand, &notificationv1.SendRecoveryRequest{
		UserId: userID.String(), RescueToken: token, ExpiresAt: timestamppb.New(expiresAt),
	}, id)
	if errors.Is(err, messaging.ErrUnconfirmed) {
		// Most likely the broker has it. If not, the user asks again after the cooldown.
		slog.WarnContext(ctx, "recovery link not confirmed", "message_id", id)
		return nil
	}
	return err
}
