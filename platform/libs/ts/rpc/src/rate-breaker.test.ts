import { CircuitState } from 'cockatiel';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { RateBreaker } from './rate-breaker.ts';

const breaker = () => new RateBreaker({ rate: 0.5, minCalls: 20, windowMs: 10_000 });

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

/** Same scenarios as the Go client's breaker. */
it.each([
  ['19 failures', 0, 19, false],
  ['20 failures', 0, 20, true],
  ['exactly half', 10, 10, true],
  ['a quarter', 60, 20, false],
])('%s → open=%s', (_name, successes, failures, open) => {
  const b = breaker();
  for (let i = 0; i < successes; i++) b.success(CircuitState.Closed);
  let opened = false;
  for (let i = 0; i < failures; i++) opened = b.failure(CircuitState.Closed);
  expect(opened).toBe(open);
});

it('forgets failures older than the window', () => {
  const b = breaker();
  for (let i = 0; i < 19; i++) b.failure(CircuitState.Closed);
  vi.advanceTimersByTime(3_600_000);
  expect(b.failure(CircuitState.Closed)).toBe(false);
});

it('reopens on one failed probe', () => {
  expect(breaker().failure(CircuitState.HalfOpen)).toBe(true);
});
