import { describe, expect, it } from 'vitest';
import { createKeyTracker } from './idempotency-key';

const tracker = () => {
  let count = 0;
  return createKeyTracker(() => `key-${++count}`);
};

describe('createKeyTracker', () => {
  it('reuses the key for a double submission', () => {
    const keys = tracker();
    expect(keys.keyFor(['a'])).toBe('key-1');
    expect(keys.keyFor(['a'])).toBe('key-1');
  });

  it.each(['service_unavailable', 'request_in_progress', 'rate_limited', 'internal_error'])(
    'reuses the key after %s',
    (code) => {
      const keys = tracker();
      keys.keyFor(['a']);
      keys.settle(code);
      expect(keys.keyFor(['a'])).toBe('key-1');
    },
  );

  it.each(['already_exists', 'invalid_request', 'idempotency_key_reused', 'not_found', undefined])(
    'starts a new attempt after a final outcome: %s',
    (code) => {
      const keys = tracker();
      keys.keyFor(['a']);
      keys.settle(code);
      expect(keys.keyFor(['a'])).toBe('key-2');
    },
  );

  it('starts a new attempt when a value changes', () => {
    const keys = tracker();
    keys.keyFor(['a', 'b']);
    keys.settle('service_unavailable');
    expect(keys.keyFor(['a', 'c'])).toBe('key-2');
  });

  it('goes on with the key of an attempt posted before the page hydrated', () => {
    const keys = tracker();
    expect(keys.keyFor(['a'], 'posted')).toBe('posted');
    expect(keys.keyFor(['a'], 'posted')).toBe('posted');
    expect(keys.keyFor(['b'], 'posted')).toBe('key-1');
  });
});
