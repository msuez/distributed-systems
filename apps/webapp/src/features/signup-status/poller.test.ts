import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createPoller } from './poller';
import type { SignupProgress } from './progress';

const setup = (answer: () => Promise<SignupProgress>) => {
  const check = vi.fn(answer);
  const report = vi.fn();
  const giveUp = vi.fn();
  return { check, report, giveUp, poller: createPoller({ check, report, giveUp }) };
};
const pending = async (): Promise<SignupProgress> => ({ state: 'pending' });
const advance = (ms: number) => vi.advanceTimersByTimeAsync(ms);

describe('poller', () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it('checks after a second, or right away when asked to', async () => {
    const later = setup(pending);
    later.poller.start();
    await advance(999);
    expect(later.check).toHaveBeenCalledTimes(0);
    await advance(1);
    expect(later.check).toHaveBeenCalledTimes(1);

    const now = setup(pending);
    now.poller.start(true);
    expect(now.check).toHaveBeenCalledTimes(1);
  });

  it('never has two requests in flight', async () => {
    const { check, poller } = setup(() => new Promise(() => {}));
    poller.start();
    await advance(20_000);
    poller.pause();
    poller.resume();
    expect(check).toHaveBeenCalledTimes(1);
  });

  it('does not ask while paused, and asks again on resume', async () => {
    const { check, poller, giveUp } = setup(pending);
    poller.start();
    poller.pause();
    await advance(200_000);
    expect(check).toHaveBeenCalledTimes(0);
    poller.resume();
    expect(check).toHaveBeenCalledTimes(1);
    expect(giveUp).not.toHaveBeenCalled();
  });

  it('gives up after about 90 visible seconds', async () => {
    const { check, poller, giveUp } = setup(pending);
    poller.start();
    await advance(100_000);
    expect(giveUp).toHaveBeenCalledTimes(1);
    const calls = check.mock.calls.length;
    await advance(100_000);
    expect(check).toHaveBeenCalledTimes(calls);
    expect(calls).toBeLessThan(35);
  });

  it('stops at a final answer', async () => {
    const { check, report, poller } = setup(async () => ({ state: 'active' }));
    poller.start();
    await advance(10_000);
    expect(report).toHaveBeenCalledWith({ state: 'active' });
    expect(check).toHaveBeenCalledTimes(1);
  });

  it('keeps the wait the server asked for, also across a pause', async () => {
    const { check, poller } = setup(async () => ({ state: 'unavailable', retryAfter: 30 }));
    poller.start();
    await advance(1000);
    poller.pause();
    poller.resume();
    await advance(29_999);
    expect(check).toHaveBeenCalledTimes(1);
    await advance(1);
    expect(check).toHaveBeenCalledTimes(2);
  });

  it('reports nothing once stopped', async () => {
    const { report, poller } = setup(pending);
    poller.start(true);
    poller.stop();
    await advance(10_000);
    expect(report).not.toHaveBeenCalled();
  });
});
