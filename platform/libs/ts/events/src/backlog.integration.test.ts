import { setTimeout as sleep } from 'node:timers/promises';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { harness } from './testing/harness.ts';
import { userRegistered } from './testing/kafka.ts';

const wait = { timeout: 30_000 };
let test: ReturnType<typeof harness>;
afterEach(() => test.close());

describe('a consumer with a backlog', () => {
  it('skips nothing when partitions move away and back while it has stopped reading', async () => {
    test = harness();
    await test.createTopic();
    const ids = [0, 1, 2].flatMap((p) => Array.from({ length: 600 }, (_, i) => `${p}:${i}`));
    await test.sendBatch(
      ids.map((id) => ({ ...userRegistered(id), partition: Number(id.split(':')[0]) })),
    );
    let broken = true;
    const tried = { a: 0, b: 0 };
    const handled = new Set<string>();
    const start = (member: 'a' | 'b') =>
      test.start(
        async ({ userId }) => {
          tried[member]++;
          if (broken) throw new Error('broken');
          handled.add(userId);
        },
        { retryDelaysMs: [200], giveUpAfterMs: 600_000, readAhead: 900 },
      );
    start('a');
    await vi.waitFor(() => expect(tried.a).toBeGreaterThan(5), wait);
    const second = start('b');
    await vi.waitFor(() => expect(tried.b).toBeGreaterThan(0), wait);
    await sleep(2000);
    await second.close();
    await sleep(2000);
    broken = false;

    await vi.waitFor(async () => expect(await test.committed()).toEqual([600, 600, 600]), wait);
    expect(ids.filter((id) => !handled.has(id))).toEqual([]);
  });
});
