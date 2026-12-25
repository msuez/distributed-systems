package rpc

import (
	"context"

	"github.com/failsafe-go/failsafe-go/circuitbreaker"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// circuitStates are the values of ds.circuit.state.
var circuitStates = map[circuitbreaker.State]int64{
	circuitbreaker.ClosedState: 0, circuitbreaker.HalfOpenState: 1, circuitbreaker.OpenState: 2,
}

// observeCircuits reports the breaker of every method. The targets are the method keys, a fixed
// set. An error leaves the metric out and nothing else.
func observeCircuits(policies map[string]*policy) {
	_, _ = otel.Meter("distributed-systems/rpc").Int64ObservableGauge("ds.circuit.state",
		metric.WithInt64Callback(func(_ context.Context, o metric.Int64Observer) error {
			for key, p := range policies {
				o.Observe(circuitStates[p.breaker.State()], metric.WithAttributes(attribute.String("target", key)))
			}
			return nil
		}))
}
