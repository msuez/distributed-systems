package domain_test

import (
	"errors"
	"strings"
	"testing"

	"distributed-systems/apps/auth-service/internal/identity/domain"
)

func TestNewUserNormalizesInput(t *testing.T) {
	u, err := domain.NewUser("  Ada Lovelace ", " Ada@Example.COM ")
	if err != nil {
		t.Fatal(err)
	}
	if u.Name != "Ada Lovelace" || u.Email != "ada@example.com" {
		t.Errorf("got name %q, email %q", u.Name, u.Email)
	}
	if u.ID.Version() != 7 {
		t.Errorf("ID version = %d, want 7", u.ID.Version())
	}
	if u.Status != domain.StatusPending {
		t.Errorf("status = %q", u.Status)
	}
}

func TestNewUserRejectsInvalidInput(t *testing.T) {
	for name, in := range map[string][2]string{
		"blank name":     {"  ", "ada@example.com"},
		"long name":      {strings.Repeat("a", 81), "ada@example.com"},
		"NUL in name":    {"a\x00", "ada@example.com"},
		"newline inside": {"a\nb", "ada@example.com"},
		"broken UTF-8":   {"a\xff", "ada@example.com"},
		"NUL in email":   {"Ada", "\"a\x00\"@example.com"},
		"no at sign":     {"Ada", "ada.example.com"},
		"no domain":      {"Ada", "ada@"},
		"display format": {"Ada", "Ada <ada@example.com>"},
		"long email":     {"Ada", strings.Repeat("a", 250) + "@x.com"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := domain.NewUser(in[0], in[1])
			var invalid domain.ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("got %v, want a ValidationError", err)
			}
		})
	}
}

func TestCheckPasswordLength(t *testing.T) {
	for password, valid := range map[string]bool{
		strings.Repeat("a", 9):   false,
		strings.Repeat("ñ", 10):  true,
		strings.Repeat("a", 128): true,
		strings.Repeat("a", 129): false,
	} {
		if err := domain.CheckPassword(password); (err == nil) != valid {
			t.Errorf("length %d: got %v, want valid=%v", len(password), err, valid)
		}
	}
}
