import { setTimeout as sleep } from 'node:timers/promises';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { harness } from './testing/harness.ts';
import { userRegistered } from './testing/kafka.ts';

const wait = { timeout: 20_000 };
let test: ReturnType<typeof harness>;
afterEach(() => test.close());

/** Starts a consumer on one record and returns once its handler was called. */
async function handling(handler: () => Promise<void>, testing: object = {}) {
  test = harness();
  await test.createTopic();
  await test.send([{ ...userRegistered(), partition: 0 }]);
  let calls = 0;
  const consumption = test.start(async () => {
    calls++;
    await handler();
  }, testing);
  await vi.waitFor(() => expect(calls).toBe(1), wait);
  return consumption;
}

const timed = async (work: Promise<void>) => {
  const start = Date.now();
  await work;
  return Date.now() - start;
};

describe('close', () => {
  it('finishes the running handler and commits its record', async () => {
    let done = false;
    const consumption = await handling(async () => {
      await sleep(1000);
      done = true;
    });
    await consumption.close();
    expect(done).toBe(true);
    expect(await test.committed()).toEqual([1, -1, -1]);
  });

  it('does not wait for a handler that hangs', async () => {
    const consumption = await handling(() => new Promise(() => {}), { shutdownTimeoutMs: 1000 });
    expect(await timed(consumption.close())).toBeLessThan(4000);
    expect(await test.committed()).toEqual([-1, -1, -1]);
  });

  it('does not wait for the pause before a retry', async () => {
    const consumption = await handling(
      async () => {
        throw new Error('broken');
      },
      { retryDelaysMs: [60_000], giveUpAfterMs: 600_000 },
    );
    await vi.waitFor(() => expect(test.lines.join()).toContain('will retry'), wait);
    expect(await timed(consumption.close())).toBeLessThan(4000);
    expect(await test.committed()).toEqual([-1, -1, -1]);
  });
});

describe('the dead topic', () => {
  it('that cannot be written to keeps the record uncommitted until it can', async () => {
    test = harness();
    await test.createTopic();
    test.start(async () => {});
    await vi.waitFor(async () => expect(await test.committed(test.dead)).toHaveLength(3), wait);
    await test.send([{ ...userRegistered(), partition: 1 }]);
    await test.waitCommitted([-1, 1, -1]);

    await test.deleteTopic(test.dead);
    await test.send([{ ...userRegistered(), partition: 0, headers: {} }]);
    await vi.waitFor(() => expect(test.lines.join()).toContain('not moved'), { timeout: 40_000 });
    expect((await test.committed())[0]).toBe(-1);

    await test.createTopic(test.dead);
    await vi.waitFor(async () => expect((await test.committed())[0]).toBe(1), { timeout: 40_000 });
    const dead = await test.read();
    await vi.waitFor(() => expect(dead).toHaveLength(1), wait);
  }, 90_000);
});
