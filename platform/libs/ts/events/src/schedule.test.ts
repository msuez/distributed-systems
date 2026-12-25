import { describe, expect, it } from 'vitest';
import { retryDelay, SCHEDULE } from './schedule.ts';

const exact = () => 0.5;

describe('retryDelay', () => {
  it('waits 1 s, 5 s, 30 s and then every 60 s until about 5 minutes have passed', () => {
    const waits: number[] = [];
    let elapsed = 0;
    for (let retry = 0; ; retry++) {
      const wait = retryDelay(SCHEDULE, retry, elapsed, exact);
      if (wait === undefined) break;
      waits.push(wait);
      elapsed += wait;
    }
    expect(waits).toEqual([1000, 5000, 30_000, 60_000, 60_000, 60_000, 60_000, 60_000]);
  });

  it('spreads each wait by 20% either way', () => {
    expect(retryDelay(SCHEDULE, 1, 1000, () => 0)).toBe(4000);
    expect(retryDelay(SCHEDULE, 1, 1000, () => 1)).toBe(6000);
  });

  it('counts the time spent, not only the waits', () => {
    expect(retryDelay(SCHEDULE, 3, 300_000, exact)).toBeUndefined();
  });
});
