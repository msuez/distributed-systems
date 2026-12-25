import { fromBinary } from '@bufbuild/protobuf';
import { commandSchema } from '@ds/rpc';
import { context, propagation, ROOT_CONTEXT } from '@opentelemetry/api';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { testBroker } from './testing/broker.ts';
import { notificationHandlers } from './testing/handlers.ts';
import { enableTracing } from './testing/tracing.ts';

const userId = '0199a1b2-0000-7000-8000-000000000001';
const body = { userId, name: 'Ada', email: 'ada@example.com' };
const uuidV7 = /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
let broker: Awaited<ReturnType<typeof testBroker>>;

beforeEach(async () => {
  broker = await testBroker();
});
afterEach(() => broker.close());

const workQueue = (target: string) => ({
  'x-queue-type': 'quorum' as const,
  'x-dead-letter-exchange': '',
  'x-dead-letter-routing-key': target,
  'x-dead-letter-strategy': 'at-least-once',
  'x-overflow': 'reject-publish' as const,
});

describe('rpcAsyncRequest', () => {
  it('leaves a persistent protobuf message in the target queue once confirmed', async () => {
    const messaging = broker.connect();
    const messageId = '0199a1b2-0000-7000-8000-0000000000aa';
    await messaging.rpcAsyncRequest('notification:create-contact', body, { messageId });

    const message = await broker.get(broker.queue('notification'));
    expect(message).toMatchObject({
      messageId,
      type: 'notification:create-contact',
      contentType: 'application/protobuf',
      durable: true,
    });
    const schema = commandSchema('notification:create-contact');
    expect(fromBinary(schema, message?.rawBody as Buffer)).toMatchObject(body);
  });

  it('creates a UUIDv7 message id when given none', async () => {
    await broker.connect().rpcAsyncRequest('notification:delete-contact', { userId });
    const message = await broker.get(broker.queue('notification'));
    expect(message?.messageId).toMatch(uuidV7);
  });

  it('declares the five queues of its target with exactly the protocol arguments', async () => {
    await broker.connect().rpcAsyncRequest('auth:contact-created', { userId });
    const work = broker.queue('auth');
    const expected = {
      [work]: workQueue(`${work}.dead`),
      [`${work}.retry.1s`]: workQueue(work),
      [`${work}.retry.5s`]: workQueue(work),
      [`${work}.retry.30s`]: workQueue(work),
      [`${work}.dead`]: { 'x-queue-type': 'quorum' as const, 'x-message-ttl': 604_800_000 },
    };
    for (const [queue, args] of Object.entries(expected)) {
      await broker.raw.queueDeclare({ queue, passive: true });
      // Redeclaring with different arguments is refused by the broker.
      await broker.raw.queueDeclare({ queue, durable: true, arguments: args });
    }
  });

  it('fails when the target queue is missing', async () => {
    const messaging = broker.connect();
    await messaging.rpcAsyncRequest('notification:delete-contact', { userId });
    await broker.raw.queueDelete({ queue: broker.queue('notification') });

    await expect(
      messaging.rpcAsyncRequest('notification:delete-contact', { userId }),
    ).rejects.toThrow(/returned/);
    await messaging.rpcAsyncRequest('notification:delete-contact', { userId });
    expect(await broker.count(broker.queue('notification'))).toBe(1);
  });

  it('fails within about 3 s when the broker is unreachable', async () => {
    const messaging = broker.connect({ url: 'amqp://ds:local-only@127.0.0.1:1' });
    const start = Date.now();
    await expect(
      messaging.rpcAsyncRequest('notification:delete-contact', { userId }),
    ).rejects.toThrow();
    expect(Date.now() - start).toBeLessThan(4500);
  });
});

describe('trace context', () => {
  let disable = () => {};

  beforeAll(() => {
    disable = enableTracing();
  });
  afterAll(() => disable());

  it('travels from the sender to the handler and into what the handler sends', async () => {
    const traceparent = '00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01';
    const messaging = broker.connect();
    messaging.consume(
      'notification',
      notificationHandlers({
        'notification:delete-contact': ({ userId }) =>
          messaging.rpcAsyncRequest('auth:contact-created', { userId }),
      }),
    );
    const incoming = propagation.extract(ROOT_CONTEXT, { traceparent });
    await context.with(incoming, () =>
      messaging.rpcAsyncRequest('notification:delete-contact', { userId }),
    );

    const reply = await vi.waitFor(
      async () => {
        const message = await broker.get(broker.queue('auth'));
        expect(message).toBeDefined();
        return message;
      },
      { timeout: 10_000 },
    );
    // Nothing else a propagator writes goes on the wire.
    expect(reply?.headers).toEqual({ traceparent });
  });
});
