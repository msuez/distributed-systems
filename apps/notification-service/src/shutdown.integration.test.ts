import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { fileURLToPath } from 'node:url';
import { connectMessaging } from '@ds/messaging';
import { url as amqpUrl, recordingLogger, testBroker } from '@ds/messaging/testing/broker.ts';
import { proxyTo } from '@ds/messaging/testing/proxy.ts';
import { beforeAll, describe, expect, it, vi } from 'vitest';
import { databaseUrl, migrate, newId } from './testing/database.ts';

beforeAll(migrate);

describe('SIGTERM while a statement hangs', () => {
  it('exits in bounded time, and the command is still queued', async () => {
    const broker = await testBroker();
    const proxy = await proxyTo(databaseUrl);
    const port = 19_000 + Math.floor(Math.random() * 1000);
    const server = spawn('node', [fileURLToPath(new URL('./server.ts', import.meta.url))], {
      env: {
        ...process.env,
        AMQP_URL: amqpUrl,
        NOTIFICATION_DATABASE_URL: proxy.url,
        KAFKA_BROKERS: '127.0.0.1:1',
        WEB_URL: 'http://localhost:3000',
        PORT: String(port),
      },
      stdio: 'ignore',
    });
    const exit = once(server, 'exit');
    const sender = connectMessaging({ url: amqpUrl, logger: recordingLogger().logger });
    try {
      await vi.waitFor(
        async () => {
          expect((await fetch(`http://127.0.0.1:${port}/readyz`)).status).toBe(200);
        },
        { timeout: 10_000 },
      );
      proxy.goSilent();
      const messageId = newId();
      await sender.rpcAsyncRequest(
        'notification:delete-contact',
        { userId: newId() },
        { messageId },
      );
      await vi.waitFor(() => expect(proxy.swallowed()).toBeGreaterThan(0), { timeout: 10_000 });

      const start = Date.now();
      server.kill('SIGTERM');
      expect((await exit)[0]).toBe(0);
      expect(Date.now() - start).toBeLessThan(12_000);
      // Also takes it off the queue, which this test shares with the running service.
      await vi.waitFor(
        async () => expect((await broker.get('notification.commands'))?.messageId).toBe(messageId),
        { timeout: 10_000 },
      );
    } finally {
      server.kill('SIGKILL');
      await sender.close();
      await proxy.close();
      await broker.close();
    }
  }, 40_000);
});
