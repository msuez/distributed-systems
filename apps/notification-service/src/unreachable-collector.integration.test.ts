import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { fileURLToPath } from 'node:url';
import { url as amqpUrl } from '@ds/messaging/testing/broker.ts';
import { beforeAll, expect, it, onTestFinished } from 'vitest';
import { databaseUrl, migrate } from './testing/database.ts';

beforeAll(migrate);

it('exits on time when nothing answers at the address of the collector', async () => {
  const server = spawn('node', [fileURLToPath(new URL('./server.ts', import.meta.url))], {
    env: {
      ...process.env,
      AMQP_URL: amqpUrl,
      NOTIFICATION_DATABASE_URL: databaseUrl,
      KAFKA_BROKERS: '127.0.0.1:1',
      WEB_URL: 'http://app.localhost:8090',
      PORT: '0',
      OTEL_EXPORTER_OTLP_ENDPOINT: 'http://10.255.255.1:4318',
    },
  });
  onTestFinished(() => void server.kill('SIGKILL'));
  const exit = once(server, 'exit');
  await once(server.stdout, 'data');
  const before = Date.now();
  server.kill('SIGTERM');
  expect(await exit).toEqual([0, null]);
  expect(Date.now() - before).toBeLessThan(10_000);
}, 30_000);
