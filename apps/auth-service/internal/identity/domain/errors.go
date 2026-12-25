package domain

import "errors"

// ErrEmailTaken means another live account uses the email.
var ErrEmailTaken = errors.New("email is already registered")

// ValidationError explains which input broke a rule.
type ValidationError struct{ Message string }

func (e ValidationError) Error() string { return e.Message }
