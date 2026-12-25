package rpc

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	authv1 "distributed-systems/platform/libs/go/gen/auth/v1"
)

// methods lists every callable method as "<service>:<action>". Add one line per contract method.
var methods = map[string]protoreflect.MethodDescriptor{
	"auth:signup":           method(authv1.File_auth_v1_auth_service_proto, "AuthService", "Signup"),
	"auth:signin":           method(authv1.File_auth_v1_auth_service_proto, "AuthService", "Signin"),
	"auth:get-profile":      method(authv1.File_auth_v1_auth_service_proto, "AuthService", "GetProfile"),
	"auth:list-users":       method(authv1.File_auth_v1_auth_service_proto, "AuthService", "ListUsers"),
	"auth:get-user":         method(authv1.File_auth_v1_auth_service_proto, "AuthService", "GetUser"),
	"auth:request-recovery": method(authv1.File_auth_v1_auth_service_proto, "AuthService", "RequestRecovery"),
	"auth:reset-password":   method(authv1.File_auth_v1_auth_service_proto, "AuthService", "ResetPassword"),
}

func method(file protoreflect.FileDescriptor, service, name protoreflect.Name) protoreflect.MethodDescriptor {
	return file.Services().ByName(service).Methods().ByName(name)
}

func lookup(key string) (target string, m protoreflect.MethodDescriptor, err error) {
	m, ok := methods[key]
	if !ok {
		return "", nil, fmt.Errorf("rpc: unknown method %q", key)
	}
	target, _, _ = strings.Cut(key, ":")
	return target, m, nil
}

func fullName(m protoreflect.MethodDescriptor) string {
	return fmt.Sprintf("/%s/%s", m.Parent().FullName(), m.Name())
}
