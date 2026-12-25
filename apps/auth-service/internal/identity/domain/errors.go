package domain

import "errors"

// ErrEmailTaken means another live account uses the email.
var ErrEmailTaken = errors.New("email is already registered")

// ErrUserNotFound means no live account matches.
var ErrUserNotFound = errors.New("user not found")

// ValidationError explains which input broke a rule.
type ValidationError struct{ Message string }

func (e ValidationError) Error() string { return e.Message }

// ErrUnauthenticated means the credentials or the session cannot be accepted. It never says why,
// so it does not reveal which accounts exist.
var ErrUnauthenticated = errors.New("authentication failed")

// ErrRescueTokenInvalid is the one answer for an unknown, used, revoked or expired rescue token.
var ErrRescueTokenInvalid = errors.New("the recovery link is invalid or has expired")
