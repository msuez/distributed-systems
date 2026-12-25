// Metric instruments made on first use: the meter provider is only set once telemetry starts.
import { type Meter, type MeterProvider, metrics } from '@opentelemetry/api';

/** The bucket edges of a duration in seconds: the default ones are meant for milliseconds. */
export const SECONDS = {
  unit: 's',
  advice: {
    explicitBucketBoundaries: [
      0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1, 2.5, 5, 7.5, 10,
    ],
  },
};

export function instruments<T>(scope: string, create: (meter: Meter) => T): () => T {
  const made = new WeakMap<MeterProvider, T>();
  return () => {
    const provider = metrics.getMeterProvider();
    let value = made.get(provider);
    if (!value) {
      value = create(provider.getMeter(scope));
      made.set(provider, value);
    }
    return value;
  };
}
