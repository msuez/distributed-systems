import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { testBroker } from './testing/broker.ts';

const userId = '0199a1b2-0000-7000-8000-000000000001';
let broker: Awaited<ReturnType<typeof testBroker>>;

beforeEach(async () => {
  broker = await testBroker();
});
afterEach(() => broker.close());

describe('a broker that is down', () => {
  it('does not stop a consumer from starting, which consumes once it is back', async () => {
    const proxy = await broker.proxy();
    const down = proxy.cut(1500);
    const messaging = broker.connect({ url: proxy.url });
    let handled = 0;
    messaging.consume('notification', {
      'notification:create-contact': async () => {},
      'notification:delete-contact': async () => {
        handled++;
      },
    });
    await down;
    await broker.connect().rpcAsyncRequest('notification:delete-contact', { userId });
    await vi.waitFor(() => expect(handled).toBe(1), { timeout: 15_000 });
  }, 30_000);

  it('does not stop a consumer from closing', async () => {
    const messaging = broker.connect({ url: 'amqp://ds:local-only@127.0.0.1:1' });
    messaging.consume('notification', {
      'notification:create-contact': async () => {},
      'notification:delete-contact': async () => {},
    });
    await new Promise((resolve) => setTimeout(resolve, 500));
    const start = Date.now();
    await messaging.close();
    expect(Date.now() - start).toBeLessThan(5000);
    expect(broker.lines.join()).not.toContain('local-only');
  }, 30_000);
});
