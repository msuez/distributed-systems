package telemetry_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"distributed-systems/platform/libs/go/telemetry"
)

type sqlError struct{}

func (sqlError) Error() string    { return "duplicate ada@example.com" }
func (sqlError) SQLState() string { return "23505" }

func TestErrorClassNeverRepeatsTheMessage(t *testing.T) {
	cases := map[string]error{
		"23505":               fmt.Errorf("insert ada@example.com: %w", sqlError{}),
		"Unavailable":         fmt.Errorf("call: %w", status.Error(codes.Unavailable, "secret")),
		"deadline_exceeded":   fmt.Errorf("wait: %w", context.DeadlineExceeded),
		"canceled":            context.Canceled,
		"*errors.errorString": fmt.Errorf("outer: %w", errors.New("secret")),
	}
	for want, err := range cases {
		if got := telemetry.ErrorClass(err); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
