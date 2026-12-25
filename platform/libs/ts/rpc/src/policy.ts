import { Code, ConnectError } from '@connectrpc/connect';
import {
  bulkhead,
  circuitBreaker,
  ExponentialBackoff,
  fullJitterGenerator,
  handleWhen,
  noop,
  retry,
  wrap,
} from 'cockatiel';
import { RateBreaker } from './rate-breaker.ts';

export const limits = {
  attemptMs: 1_000,
  callMs: 3_000,
  maxRetries: 2,
  backoffMs: { initialDelay: 100, maxDelay: 1_000 },
  breaker: { rate: 0.5, minCalls: 20, windowMs: 10_000 },
  halfOpenAfterMs: 10_000,
  maxInFlight: 100,
} as const;

/** Canceled is a broken connection: this client never cancels a call itself. */
const transient = new Set([Code.Unavailable, Code.DeadlineExceeded, Code.Canceled]);

/**
 * Only failures to get an answer are retried or open the circuit. An answer such as Internal does
 * not, or one caller sending a request that triggers a bug could cut the service off for everyone.
 */
const isTransient = (error: unknown) => error instanceof ConnectError && transient.has(error.code);

/** One policy per method, so a flood of slow calls to one cannot cut off the others. */
export function createPolicy() {
  const inFlight = bulkhead(limits.maxInFlight);
  const breaker = circuitBreaker(handleWhen(isTransient), {
    halfOpenAfter: limits.halfOpenAfterMs,
    breaker: new RateBreaker(limits.breaker),
  });
  const retries = retry(handleWhen(isTransient), {
    maxAttempts: limits.maxRetries,
    backoff: new ExponentialBackoff({ ...limits.backoffMs, generator: fullJitterGenerator }),
  });

  const execute = async <T>(retryable: boolean, call: () => Promise<T>): Promise<T> => {
    const policy = wrap(inFlight, retryable ? retries : noop, breaker);
    const outcome = await policy.execute(() => asOutcome(call));
    if ('error' in outcome) throw outcome.error;
    return outcome.value;
  };
  return Object.assign(execute, { state: () => breaker.state });
}

/** Returns other errors as values, because the breaker only counts calls that settle as success. */
async function asOutcome<T>(call: () => Promise<T>): Promise<{ value: T } | { error: unknown }> {
  try {
    return { value: await call() };
  } catch (error) {
    if (isTransient(error)) throw error;
    return { error };
  }
}
