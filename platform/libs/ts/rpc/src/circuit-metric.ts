import { metrics } from '@opentelemetry/api';
import { CircuitState } from 'cockatiel';

/** 0 closed, 1 half-open, 2 open. Isolating a circuit, which nothing here does, would read as open. */
const value = (state: CircuitState) => {
  if (state === CircuitState.Closed) return 0;
  return state === CircuitState.HalfOpen ? 1 : 2;
};

/**
 * Reports a circuit until the process ends. An open one turns half-open when the next call finds the
 * wait over, so without calls it keeps reading open.
 */
export function observeCircuit(target: string, state: () => CircuitState) {
  metrics
    .getMeter('@ds/rpc')
    .createObservableGauge('ds.circuit.state')
    .addCallback((result) => result.observe(value(state()), { target }));
}
