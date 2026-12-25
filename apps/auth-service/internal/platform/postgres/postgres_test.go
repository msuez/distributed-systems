package postgres_test

import (
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"distributed-systems/apps/auth-service/internal/platform/postgres"
)

func TestIsUnavailable(t *testing.T) {
	_, refused := pgconn.Connect(t.Context(), "postgres://x@127.0.0.1:1/x?sslmode=disable&connect_timeout=1")
	for name, c := range map[string]struct {
		err  error
		want bool
	}{
		"refused":          {fmt.Errorf("begin: %w", refused), true},
		"connection lost":  {io.ErrUnexpectedEOF, true},
		"shutting down":    {&pgconn.PgError{Code: "57P01"}, true},
		"too many clients": {&pgconn.PgError{Code: "53300"}, true},
		"unique violation": {&pgconn.PgError{Code: "23505"}, false},
		"other":            {errors.New("x"), false},
		"none":             {nil, false},
	} {
		if got := postgres.IsUnavailable(c.err); got != c.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}
