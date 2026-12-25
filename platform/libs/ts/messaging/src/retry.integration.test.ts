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

const dead = () => broker.queue('notification', '.dead');
const fromDead = () =>
  vi.waitFor(
    async () => {
      const message = await broker.get(dead());
      expect(message).toBeDefined();
      return message;
    },
    { timeout: 10_000 },
  );

function consume(handler: (attempt: number) => Promise<void>, handlerTimeoutMs?: number) {
  const messaging = broker.connect(handlerTimeoutMs ? { testing: { handlerTimeoutMs } } : {});
  const seen: { messageId: string; at: number }[] = [];
  messaging.consume(
    'notification',
    notificationHandlers({
      'notification:delete-contact': async (_body, { messageId }) => {
        seen.push({ messageId, at: Date.now() });
        await handler(seen.length);
      },
    }),
  );
  return { messaging, seen };
}

describe('a failing handler', () => {
  it('runs after each of the three delays, then parks the message with x-attempt', async () => {
    const { messaging, seen } = consume(async () => {
      throw new Error('boom ada@example.com');
    });
    const messageId = randomUUIDv7();
    await messaging.rpcAsyncRequest('notification:delete-contact', { userId }, { messageId });

    const message = await fromDead();
    expect(message).toMatchObject({ messageId, type: 'notification:delete-contact' });
    expect(message?.headers?.['x-attempt']).toBe('3');
    expect(seen.map((delivery) => delivery.messageId)).toEqual(Array(4).fill(messageId));
    const gaps = seen.slice(1).map((delivery, i) => delivery.at - (seen[i]?.at ?? 0));
    // Each delay is 100, 200 and 300 ms, give or take 20%.
    expect(gaps[0]).toBeGreaterThanOrEqual(80);
    expect(gaps[1]).toBeGreaterThanOrEqual(160);
    expect(gaps[2]).toBeGreaterThanOrEqual(240);
    expect(await broker.count(broker.queue('notification'))).toBe(0);
    expect(broker.lines.join()).not.toContain('ada@example.com');
    expect(broker.lines.join()).toContain(messageId);
  });

  it('is done once a retry succeeds', async () => {
    const { messaging, seen } = consume(async (attempt) => {
      if (attempt < 3) throw new Error('boom');
    });
    await messaging.rpcAsyncRequest('notification:delete-contact', { userId });
    await vi.waitFor(() => expect(seen).toHaveLength(3), { timeout: 10_000 });
    await new Promise((resolve) => setTimeout(resolve, 500));
    expect(seen).toHaveLength(3);
    expect(await broker.count(dead())).toBe(0);
  });

  it('counts a handler that takes too long as failed', async () => {
    const { messaging, seen } = consume(async (attempt) => {
      if (attempt === 1) await new Promise((resolve) => setTimeout(resolve, 2000));
    }, 100);
    await messaging.rpcAsyncRequest('notification:delete-contact', { userId });
    await vi.waitFor(() => expect(seen).toHaveLength(2), { timeout: 1500 });
  });

  it('aborts the signal of an attempt that took too long, and of no other', async () => {
    const signals: (AbortSignal | undefined)[] = [];
    const messaging = broker.connect({ testing: { handlerTimeoutMs: 100 } });
    messaging.consume(
      'notification',
      notificationHandlers({
        'notification:delete-contact': async (_body, { signal }) => {
          signals.push(signal);
          if (signals.length === 1) await new Promise((resolve) => setTimeout(resolve, 500));
        },
      }),
    );
    await messaging.rpcAsyncRequest('notification:delete-contact', { userId });
    await vi.waitFor(() => expect(signals).toHaveLength(2), { timeout: 10_000 });
    expect(signals.map((signal) => signal?.aborted)).toEqual([true, false]);
  });

  it('never runs more than 10 handlers at once', async () => {
    let running = 0;
    let most = 0;
    const { messaging, seen } = consume(async () => {
      most = Math.max(most, ++running);
      await new Promise((resolve) => setTimeout(resolve, 50));
      running--;
    });
    const send = () => messaging.rpcAsyncRequest('notification:delete-contact', { userId });
    await Promise.all(Array.from({ length: 30 }, send));
    await vi.waitFor(() => expect(seen).toHaveLength(30), { timeout: 10_000 });
    expect(most).toBe(10);
  });
});

describe('a message that cannot be processed', () => {
  const messageId = randomUUIDv7();
  const type = 'notification:delete-contact';
  it.each([
    ['has an undecodable body', { type, messageId }, Buffer.from([0xff, 0xff, 0xff])],
    ['has an unknown type', { type: 'notification:dance', messageId }, Buffer.alloc(0)],
    ['has a type of another service', { type: 'auth:contact-created', messageId }, Buffer.alloc(0)],
    ['has no message id', { type }, Buffer.alloc(0)],
    ['has an invalid message id', { type, messageId: 'one' }, Buffer.alloc(0)],
  ])('goes straight to the dead queue when it %s', async (_case, properties, body) => {
    const { seen } = consume(async () => {});
    // The consumer declares its queues on its own time.
    await vi.waitFor(() => broker.count(dead()), { timeout: 10_000 });
    const publisher = broker.raw.createPublisher({ confirm: true });
    await publisher.send(
      {
        ...properties,
        routingKey: broker.queue('notification'),
        contentType: 'application/protobuf',
      },
      body,
    );
    await publisher.close();

    const message = await fromDead();
    expect(message?.type).toBe(properties.type);
    expect(message?.headers?.['x-attempt']).toBeUndefined();
    expect(seen).toHaveLength(0);
  });
});
