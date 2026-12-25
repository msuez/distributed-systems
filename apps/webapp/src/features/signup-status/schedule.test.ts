import { describe, expect, it } from 'vitest';
import { nextDelay } from './schedule';

describe('polling schedule', () => {
  it('asks about once a second at first, then slows down', () => {
    expect(nextDelay(0)).toBe(1000);
    expect(nextDelay(9_999)).toBe(1000);
    expect(nextDelay(10_000)).toBe(2000);
    expect(nextDelay(30_000)).toBe(5000);
  });

  it('stops after 90 seconds', () => {
    expect(nextDelay(89_999)).toBe(5000);
    expect(nextDelay(90_000)).toBeNull();
  });

  it('waits at least as long as the server asked', () => {
    expect(nextDelay(0, 30)).toBe(30_000);
    expect(nextDelay(40_000, 2)).toBe(5000);
  });
});
