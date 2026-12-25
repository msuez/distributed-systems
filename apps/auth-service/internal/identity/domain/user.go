// Package domain holds the identity rules. It depends on no framework.
package domain

import (
	"net/mail"
	"strings"
	"time"
	"unicode"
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
	// SessionVersion invalidates the tokens issued before it last changed.
	SessionVersion int32
	// CreatedAt is set by the store.
	CreatedAt time.Time
}

// NewUser validates and normalizes the input of a registration.
func NewUser(name, email string) (User, error) {
	name = strings.TrimSpace(name)
	if !isPlainText(name) {
		return User{}, ValidationError{"name contains characters that are not allowed"}
	}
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
	return User{ID: id, Name: name, Email: email, Status: StatusPending}, nil
}

// NormalizeEmail returns the form under which an address is stored and compared.
func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	parsed, err := mail.ParseAddress(email)
	if err != nil || !isPlainText(email) || parsed.Address != email || len(email) > maxEmailLength {
		return "", ValidationError{"email is not valid"}
	}
	return email, nil
}

// isPlainText excludes control characters, which have no use here and PostgreSQL may reject.
func isPlainText(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsFunc(s, unicode.IsControl)
}
