import { randomUUIDv7 } from 'node:crypto';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { harness } from './testing/harness.ts';
import { userRegistered } from './testing/kafka.ts';

const wait = { timeout: 20_000 };
let test: ReturnType<typeof harness>;
afterEach(() => test.close());

describe('consume', () => {
  it('handles records published before the group existed, then commits them', async () => {
    test = harness();
    await test.createTopic();
    const userId = randomUUIDv7();
    const record = userRegistered(userId);
    await test.send([{ ...record, partition: 1 }]);
    const handled: unknown[] = [];
    test.start(async (event, delivery) => {
      handled.push([event.userId, delivery.messageId]);
    });

    await vi.waitFor(() => expect(handled).toEqual([[userId, record.headers['message-id']]]), wait);
    await test.waitCommitted([-1, 1, -1]);
  });

  it('commits nothing while the handler is still running', async () => {
    test = harness();
    await test.createTopic();
    await test.send([{ ...userRegistered(), partition: 0 }]);
    const gate = Promise.withResolvers<void>();
    let started = 0;
    test.start(async () => {
      started++;
      await gate.promise;
    });

    await vi.waitFor(() => expect(started).toBe(1), wait);
    expect(await test.committed()).toEqual([-1, -1, -1]);
    gate.resolve();
    await test.waitCommitted([1, -1, -1]);
  });

  it('continues after a restart where it stopped', async () => {
    test = harness();
    await test.createTopic();
    const handled: string[] = [];
    const handler = async (event: { userId: string }) => {
      handled.push(event.userId);
    };
    const [first, second] = [randomUUIDv7(), randomUUIDv7()];
    await test.send([{ ...userRegistered(first), partition: 0 }]);
    const consumption = test.start(handler);
    await vi.waitFor(() => expect(handled).toEqual([first]), wait);
    await consumption.close();

    await test.send([{ ...userRegistered(second), partition: 0 }]);
    test.start(handler);
    await vi.waitFor(() => expect(handled).toEqual([first, second]), wait);
  });

  it('creates the topic and its dead topic when they are missing', async () => {
    test = harness();
    const handled: string[] = [];
    test.start(async (event) => {
      handled.push(event.userId);
    });
    const userId = randomUUIDv7();
    await vi.waitFor(async () => expect(await test.committed(test.dead)).toHaveLength(3), wait);
    await vi.waitFor(() => test.send([userRegistered(userId)]), wait);
    await vi.waitFor(() => expect(handled).toEqual([userId]), wait);
  });
});
