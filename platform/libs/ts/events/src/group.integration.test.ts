import { spawn } from 'node:child_process';
import { randomUUIDv7 } from 'node:crypto';
import { once } from 'node:events';
import { setTimeout as sleep } from 'node:timers/promises';
import { fileURLToPath } from 'node:url';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { harness } from './testing/harness.ts';
import { userRegistered } from './testing/kafka.ts';

const wait = { timeout: 30_000 };
let test: ReturnType<typeof harness>;
afterEach(() => test.close());

/** Two members and who handled what; records go out until both have had one. */
async function twoMembers(handler: (member: string, userId: string) => Promise<void>) {
  const calls: { member: string; userId: string; partition: number }[] = [];
  const partitions = new Map<string, number>();
  const start = (member: string) =>
    test.start(
      async ({ userId }) => {
        calls.push({ member, userId, partition: partitions.get(userId) ?? -1 });
        await handler(member, userId);
      },
      { retryDelaysMs: [100], giveUpAfterMs: 600_000 },
    );
  const sendToAll = async () => {
    const ids: string[] = [0, 1, 2].map((partition) => {
      const id = randomUUIDv7();
      partitions.set(id, partition);
      return id;
    });
    await test.send(ids.map((id, partition) => ({ ...userRegistered(id), partition })));
    return ids;
  };
  return { calls, start, sendToAll };
}

describe('the consumers of one group', () => {
  it('share the partitions, and one that leaves hands its own over', async () => {
    test = harness();
    await test.createTopic();
    const group = await twoMembers(async () => {});
    const first = group.start('a');
    group.start('b');
    await vi.waitFor(async () => {
      const from = group.calls.length;
      const ids = await group.sendToAll();
      await vi.waitFor(() => expect(group.calls.length).toBeGreaterThanOrEqual(from + 3), wait);
      const members = group.calls.filter((c) => ids.includes(c.userId)).map((c) => c.member);
      expect(new Set(members)).toEqual(new Set(['a', 'b']));
    }, wait);

    await first.close();
    const after = await group.sendToAll();
    await vi.waitFor(() => {
      const handled = group.calls.filter((c) => after.includes(c.userId));
      expect(handled.map((c) => c.member)).toEqual(['b', 'b', 'b']);
    }, wait);
  });

  it('stops retrying a record whose partition moved to another', async () => {
    test = harness();
    await test.createTopic();
    const group = await twoMembers(async () => {
      throw new Error('broken');
    });
    group.start('a');
    const ids = await group.sendToAll();
    await vi.waitFor(() => expect(new Set(group.calls.map((c) => c.userId)).size).toBe(3), wait);
    group.start('b');
    await vi.waitFor(() => expect(group.calls.map((c) => c.member)).toContain('b'), wait);
    await sleep(1000);

    const from = group.calls.length;
    await vi.waitFor(() => expect(group.calls.length).toBeGreaterThan(from + 30), wait);
    for (const id of ids) {
      const owners = group.calls.slice(from).filter((c) => c.userId === id);
      expect(new Set(owners.map((c) => c.member)).size).toBe(1);
    }
  });

  it('keeps its partition through a wait longer than the session timeout', async () => {
    test = harness();
    await test.createTopic();
    const slow = randomUUIDv7();
    let failed = false;
    const calls: { member: string; userId: string }[] = [];
    const start = (member: string) =>
      test.start(
        async ({ userId }) => {
          calls.push({ member, userId });
          if (userId !== slow || failed) return;
          failed = true;
          throw new Error('once');
        },
        { retryDelaysMs: [12_000], giveUpAfterMs: 600_000 },
      );
    start('a');
    start('b');
    const members = () => new Set(calls.map((c) => c.member));
    await vi.waitFor(async () => {
      for (const partition of [0, 1, 2]) await test.send([{ ...userRegistered(), partition }]);
      await vi.waitFor(() => expect(members().size).toBe(2), { timeout: 3000 });
    }, wait);

    await test.send([{ ...userRegistered(slow), partition: 0 }]);
    const tries = () => calls.filter((c) => c.userId === slow).map((c) => c.member);
    await vi.waitFor(() => expect(tries()).toHaveLength(2), wait);
    expect(new Set(tries()).size).toBe(1);
  });

  it('gets a record again when its process is killed before the commit', async () => {
    test = harness();
    await test.createTopic();
    const userId = randomUUIDv7();
    await test.send([{ ...userRegistered(userId), partition: 0 }]);
    const script = fileURLToPath(new URL('./testing/consumer-process.ts', import.meta.url));
    const child = spawn('node', [script], {
      env: { ...process.env, TEST_GROUP: test.group, TEST_TOPIC: test.topic },
    });
    const exit = once(child, 'exit');
    let output = '';
    child.stdout.on('data', (chunk) => {
      output += chunk;
    });
    try {
      await vi.waitFor(() => expect(output).toContain(`handling ${userId}`), wait);
      expect(await test.committed()).toEqual([-1, -1, -1]);
    } finally {
      child.kill('SIGKILL');
    }
    await exit;

    const handled: string[] = [];
    test.start(async (event) => {
      handled.push(event.userId);
    });
    await vi.waitFor(() => expect(handled).toEqual([userId]), wait);
  });
});
