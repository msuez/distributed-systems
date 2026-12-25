import { Code, ConnectError } from '@connectrpc/connect';
import {
  bulkhead,
  circuitBreaker,
  ExponentialBackoff,
  fullJitterGenerator,
  handleWhen,
  noop,
  retry,
  SamplingBreaker,
  wrap,
} from 'cockatiel';

export const limits = {
  attemptMs: 1_000,
  callMs: 3_000,
  maxRetries: 2,
  backoffMs: { initialDelay: 100, maxDelay: 1_000 },
  breaker: { threshold: 0.5, duration: 10_000, minimumRps: 2 },
  halfOpenAfterMs: 10_000,
  maxInFlight: 100,
} as const;

const TRANSIENT = new Set([Code.Unavailable, Code.DeadlineExceeded]);
const INFRASTRUCTURE = new Set([...TRANSIENT, Code.Internal, Code.Unknown]);

const hasCode = (codes: Set<Code>) => (error: unknown) =>
  error instanceof ConnectError && codes.has(error.code);

/** One policy per target: every method of a service shares its breaker and in-flight limit. */
export function createPolicy() {
  const inFlight = bulkhead(limits.maxInFlight);
  const breaker = circuitBreaker(handleWhen(hasCode(INFRASTRUCTURE)), {
    halfOpenAfter: limits.halfOpenAfterMs,
    breaker: new SamplingBreaker(limits.breaker),
  });
  const retries = retry(handleWhen(hasCode(TRANSIENT)), {
    maxAttempts: limits.maxRetries,
    backoff: new ExponentialBackoff({ ...limits.backoffMs, generator: fullJitterGenerator }),
  });
  return (retryable: boolean) => wrap(inFlight, retryable ? retries : noop, breaker);
}
