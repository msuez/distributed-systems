package domain

import "unicode/utf8"

const (
	minPasswordLength = 10
	maxPasswordLength = 128
)

// CheckPassword enforces the password policy on the plain text.
func CheckPassword(password string) error {
	if n := utf8.RuneCountInString(password); n < minPasswordLength || n > maxPasswordLength {
		return ValidationError{"password must have between 10 and 128 characters"}
	}
	return nil
}
