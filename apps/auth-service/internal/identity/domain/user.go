// Package domain holds the identity rules. It depends on no framework.
package domain

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	maxNameLength  = 80
	maxEmailLength = 254
)

// Status is the registration state of a user.
type Status string

// Registration states.
const (
	StatusPending  Status = "pending"
	StatusActive   Status = "active"
	StatusRejected Status = "rejected"
)

// User is a registered person.
type User struct {
	ID           uuid.UUID
	Name         string
	Email        string
	PasswordHash string
	Status       Status
}

// NewUser validates and normalizes the input of a registration.
func NewUser(name, email string) (User, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLength {
		return User{}, ValidationError{"name must have between 1 and 80 characters"}
	}
	email, err := NormalizeEmail(email)
	if err != nil {
		return User{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return User{}, err
	}
	return User{ID: id, Name: name, Email: email, Status: StatusActive}, nil
}

// NormalizeEmail returns the form under which an address is stored and compared.
func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(email) > maxEmailLength {
		return "", ValidationError{"email is not valid"}
	}
	return email, nil
}
