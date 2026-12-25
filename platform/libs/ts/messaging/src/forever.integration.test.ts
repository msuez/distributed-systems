import { randomUUIDv7 } from 'node:crypto';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testBroker } from './testing/broker.ts';
import { notificationHandlers } from './testing/handlers.ts';

const userId = '0199a1b2-0000-7000-8000-000000000001';
let broker: Awaited<ReturnType<typeof testBroker>>;

beforeEach(async () => {
  broker = await testBroker();
});
afterEach(() => broker.close());

function consume(handler: (attempt: number) => Promise<void>) {
  const messaging = broker.connect();
  const seen: string[] = [];
  messaging.consume(
    'notification',
    notificationHandlers({
      'notification:delete-contact': async (_body, { messageId }) => {
        seen.push(messageId);
        await handler(seen.length);
      },
    }),
    { neverDeadLetter: ['notification:delete-contact'] },
  );
  return { messaging, seen };
}

const dead = () => broker.queue('notification', '.dead');
const rounds = () => broker.lines.filter((line) => line.includes('command retried'));

describe('a command that is never dead-lettered', () => {
  it('goes round past the third attempt until it succeeds, warning each time', async () => {
    const { messaging, seen } = consume(async (attempt) => {
      if (attempt < 7) throw new Error('database away');
    });
    await messaging.rpcAsyncRequest('notification:delete-contact', { userId });

    await vi.waitFor(() => expect(seen).toHaveLength(7), { timeout: 10_000 });
    await vi.waitFor(() => expect(rounds()).toHaveLength(6), { timeout: 10_000 });
    expect(rounds().map((line) => JSON.parse(line).attempt)).toEqual([1, 2, 3, 3, 3, 3]);
    expect(await broker.count(dead())).toBe(0);
  }, 20_000);

  it('keeps x-attempt at 3 on the wire', async () => {
    const { messaging, seen } = consume(async () => {
      throw new Error('database away');
    });
    await messaging.rpcAsyncRequest('notification:delete-contact', { userId });
    await vi.waitFor(() => expect(seen.length).toBeGreaterThan(4), { timeout: 10_000 });
    await messaging.close();

    const message = await vi.waitFor(
      async () => {
        const found = await broker.get(broker.queue('notification'));
        expect(found).toBeDefined();
        return found;
      },
      { timeout: 10_000 },
    );
    expect(message?.headers?.['x-attempt']).toBe('3');
  }, 20_000);

  it('still goes to the dead queue when it cannot be processed', async () => {
    const { seen } = consume(async () => {});
    await vi.waitFor(() => broker.count(dead()), { timeout: 10_000 });
    const publisher = broker.raw.createPublisher({ confirm: true });
    await publisher.send(
      {
        routingKey: broker.queue('notification'),
        type: 'notification:delete-contact',
        messageId: randomUUIDv7(),
        contentType: 'application/protobuf',
      },
      Buffer.from([0xff, 0xff, 0xff]),
    );
    await publisher.close();

    await vi.waitFor(async () => expect(await broker.count(dead())).toBe(1), { timeout: 10_000 });
    expect(seen).toHaveLength(0);
  });
});
