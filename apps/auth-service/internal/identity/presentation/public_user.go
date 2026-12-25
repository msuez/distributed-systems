package presentation

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	"distributed-systems/apps/auth-service/internal/identity/domain"
	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

func publicUser(user domain.PublicUser) *authv1.PublicUser {
	message := &authv1.PublicUser{UserId: user.ID.String(), Status: statuses[user.Status], Name: user.Name}
	if !user.CreatedAt.IsZero() {
		message.CreatedAt = timestamppb.New(user.CreatedAt)
	}
	return message
}
