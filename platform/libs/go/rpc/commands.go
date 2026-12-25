package rpc

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
	notificationv1 "distributed-systems/platform/libs/go/gen/notification/v1"
)

// commands lists every asynchronous method as "<service>:<action>". Add one line per contract
// command. They are kept apart from methods, so Request cannot send one.
var commands = map[string]protoreflect.MethodDescriptor{
	"notification:create-contact": method(notificationv1.File_notification_v1_notification_command_service_proto, "NotificationCommandService", "CreateContact"),
	"notification:delete-contact": method(notificationv1.File_notification_v1_notification_command_service_proto, "NotificationCommandService", "DeleteContact"),
	"notification:send-recovery":  method(notificationv1.File_notification_v1_notification_command_service_proto, "NotificationCommandService", "SendRecovery"),
	"auth:contact-created":        method(authv1.File_auth_v1_auth_command_service_proto, "AuthCommandService", "ContactCreated"),
	"auth:contact-rejected":       method(authv1.File_auth_v1_auth_command_service_proto, "AuthCommandService", "ContactRejected"),
}

// Command returns the service that consumes key and the method that describes it. The method's
// input is the message body.
func Command(key string) (target string, m protoreflect.MethodDescriptor, err error) {
	m, ok := commands[key]
	if !ok {
		return "", nil, fmt.Errorf("rpc: unknown command %q", key)
	}
	target, _, _ = strings.Cut(key, ":")
	return target, m, nil
}
