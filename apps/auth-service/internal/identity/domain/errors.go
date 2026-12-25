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
