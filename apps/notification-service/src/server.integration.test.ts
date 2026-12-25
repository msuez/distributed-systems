import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { fileURLToPath } from 'node:url';
import { url as amqpUrl } from '@ds/messaging/testing/broker.ts';
import { beforeAll, describe, expect, it, vi } from 'vitest';
import { databaseUrl, migrate } from './testing/database.ts';

beforeAll(migrate);

describe('the process', () => {
  it('serves readiness, logs the shared base fields and exits cleanly on SIGTERM', async () => {
    const port = 18_000 + Math.floor(Math.random() * 1000);
    const server = spawn('node', [fileURLToPath(new URL('./server.ts', import.meta.url))], {
      env: {
        ...process.env,
        AMQP_URL: amqpUrl,
        NOTIFICATION_DATABASE_URL: databaseUrl,
        KAFKA_BROKERS: '127.0.0.1:1',
        WEB_URL: 'http://localhost:3000',
        PORT: String(port),
      },
    });
    let output = '';
    server.stdout.on('data', (chunk) => {
      output += chunk;
    });
    server.stderr.on('data', (chunk) => {
      output += chunk;
    });
    const exit = once(server, 'exit');
    try {
      await vi.waitFor(
        async () => {
          expect((await fetch(`http://127.0.0.1:${port}/readyz`)).status).toBe(200);
        },
        { timeout: 10_000 },
      );
      await vi.waitFor(() => expect(output).toContain('rabbitmq connected'), { timeout: 10_000 });
      server.kill('SIGTERM');
      expect((await exit)[0]).toBe(0);
      expect(output).toContain('"service":"notification-service"');
      expect(output).not.toContain('local-only');
    } finally {
      server.kill('SIGKILL');
    }
  }, 30_000);
});
