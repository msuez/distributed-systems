import { startSession } from '@ds/telemetry/testing/session.ts';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { testBroker } from './testing/broker.ts';
import { notificationHandlers } from './testing/handlers.ts';

const userId = '0199a1b2-0000-7000-8000-000000000001';
let broker: Awaited<ReturnType<typeof testBroker>>;
let session: Awaited<ReturnType<typeof startSession>>;

beforeEach(async () => {
  session = await startSession();
  broker = await testBroker();
});
afterEach(async () => {
  await broker.close();
  await session.close();
});

it('links the sender, the handler and what the handler sends in one trace', async () => {
  const messaging = broker.connect();
  let handled = false;
  messaging.consume(
    'notification',
    notificationHandlers({
      'notification:delete-contact': async ({ userId }) => {
        await messaging.rpcAsyncRequest('auth:contact-created', { userId });
        handled = true;
      },
    }),
  );
  await messaging.rpcAsyncRequest('notification:delete-contact', { userId });
  await vi.waitFor(() => expect(handled).toBe(true), { timeout: 10_000 });
  await messaging.close();
  await session.flush();

  const span = (name: string) => session.spans().find((s) => s.name === name);
  const sent = span('publish notification:delete-contact');
  const processed = span('process notification:delete-contact');
  const reply = span('publish auth:contact-created');
  expect(sent).toMatchObject({
    kind: 4,
    attributes: {
      'messaging.system': 'rabbitmq',
      'messaging.destination.name': 'notification:delete-contact',
      'messaging.operation.type': 'send',
    },
  });
  expect(processed).toMatchObject({ traceId: sent?.traceId, parentSpanId: sent?.spanId });
  expect(reply).toMatchObject({ traceId: sent?.traceId, parentSpanId: processed?.spanId });
});
