package rpc

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/failsafe-go/failsafe-go"
	"github.com/failsafe-go/failsafe-go/bulkhead"
	"github.com/failsafe-go/failsafe-go/circuitbreaker"
	"github.com/failsafe-go/failsafe-go/retrypolicy"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	attemptTimeout = time.Second
	callTimeout    = 3 * time.Second
	maxAttempts    = 3
	backoffInitial = 100 * time.Millisecond
	backoffMax     = time.Second

	breakerFailureRate = 0.5
	breakerMinCalls    = 20
	breakerWindow      = 10 * time.Second
	breakerOpenFor     = 10 * time.Second

	maxInFlight = 100
)

// policy guards one target: every method of a service shares its breaker and in-flight limit.
type policy struct {
	inFlight bulkhead.Bulkhead[any]
	retries  retrypolicy.RetryPolicy[any]
	breaker  circuitbreaker.CircuitBreaker[any]
}

func newPolicy() *policy {
	p := &policy{
		inFlight: bulkhead.New[any](maxInFlight),
		retries: retrypolicy.NewBuilder[any]().
			HandleIf(func(_ any, err error) bool { return isTransient(err) }).
			WithMaxAttempts(maxAttempts).
			WithDelayFunc(fullJitter).
			ReturnLastFailure().
			Build(),
	}
	p.breaker = circuitbreaker.NewBuilder[any]().
		HandleIf(func(_ any, err error) bool {
			// A cancelled probe proves nothing, so it must not close the circuit.
			return isTransient(err) || isCancelled(err) && p.breaker.IsHalfOpen()
		}).
		WithFailureRateThreshold(breakerFailureRate, breakerMinCalls, breakerWindow).
		WithDelay(breakerOpenFor).
		WithSuccessThreshold(1).
		Build()
	return p
}

func (p *policy) executor(retryable bool) failsafe.Executor[any] {
	if retryable {
		return failsafe.With[any](p.inFlight, p.retries, p.breaker)
	}
	return failsafe.With[any](p.inFlight, p.breaker)
}

// fullJitter picks a delay between zero and the exponential backoff for this attempt.
func fullJitter(exec failsafe.ExecutionAttempt[any]) time.Duration {
	ceiling := min(backoffInitial<<max(exec.Attempts()-1, 0), backoffMax)
	return rand.N(ceiling) //nolint:gosec // jitter needs no cryptographic randomness
}

// isTransient matches failures to get an answer. Only these are retried or open the circuit. An
// answer such as Internal does not, or one caller sending a request that triggers a bug could cut
// the service off for everyone.
func isTransient(err error) bool {
	code := status.Code(err)
	return code == codes.Unavailable || code == codes.DeadlineExceeded
}

func isCancelled(err error) bool {
	return status.Code(err) == codes.Canceled || errors.Is(err, context.Canceled)
}
