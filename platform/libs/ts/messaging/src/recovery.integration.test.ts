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

async function setup(handler: () => Promise<void> = async () => {}) {
  const proxy = await broker.proxy();
  const messaging = broker.connect({ url: proxy.url });
  const handled: string[] = [];
  messaging.consume(
    'notification',
    notificationHandlers({
      'notification:delete-contact': async (_body, { messageId }) => {
        await handler();
        handled.push(messageId);
      },
    }),
  );
  /** What a caller does: repeat the same message until the broker confirms it. */
  const send = (messageId: string) =>
    vi.waitFor(
      () => messaging.rpcAsyncRequest('notification:delete-contact', { userId }, { messageId }),
      { timeout: 15_000, interval: 50 },
    );
  const all = (ids: string[]) =>
    vi.waitFor(() => expect(new Set(handled)).toEqual(new Set(ids)), { timeout: 15_000 });
  return { proxy, send, handled, all };
}

describe('a cut connection loses nothing', () => {
  it('while idle', async () => {
    const { proxy, send, all } = await setup();
    const before = randomUUIDv7();
    await send(before);
    await all([before]);
    await proxy.cut();
    const after = randomUUIDv7();
    await send(after);
    await all([before, after]);
  });

  it('while publishing', async () => {
    const { proxy, send, all } = await setup();
    const warmUp = randomUUIDv7();
    await send(warmUp);
    const ids = Array.from({ length: 200 }, () => randomUUIDv7());
    const sending = Promise.all(ids.map(send));
    await proxy.cut();
    await sending;
    await all([warmUp, ...ids]);
  });

  it('while handling', async () => {
    let release = () => {};
    const gate = new Promise<void>((resolve) => {
      release = resolve;
    });
    let started = 0;
    const { proxy, send, handled } = await setup(async () => {
      started++;
      await gate;
    });
    const messageId = randomUUIDv7();
    await send(messageId);
    await vi.waitFor(() => expect(started).toBe(1), { timeout: 10_000 });
    await proxy.cut();
    release();
    // The ack went down with the connection, so the broker delivers the message again.
    await vi.waitFor(() => expect(handled).toEqual([messageId, messageId]), { timeout: 15_000 });
    await vi.waitFor(async () => expect(await broker.count(broker.queue('notification'))).toBe(0), {
      timeout: 10_000,
    });
  });
});

describe('close', () => {
  it('finishes a running handler and acks before disconnecting', async () => {
    let started = false;
    let finished = false;
    const messaging = broker.connect();
    messaging.consume(
      'notification',
      notificationHandlers({
        'notification:delete-contact': async () => {
          started = true;
          await new Promise((resolve) => setTimeout(resolve, 300));
          finished = true;
        },
      }),
    );
    await messaging.rpcAsyncRequest('notification:delete-contact', { userId });
    await vi.waitFor(() => expect(started).toBe(true), { timeout: 10_000 });
    await messaging.close();
    expect(finished).toBe(true);
    expect(await broker.count(broker.queue('notification'))).toBe(0);
  });
});
