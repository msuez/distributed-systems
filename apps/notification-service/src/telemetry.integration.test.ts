import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { fileURLToPath } from 'node:url';
import { testTopic, userRegistered } from '@ds/events/testing/kafka.ts';
import { ownKafka } from '@ds/events/testing/own-kafka.ts';
import { connectMessaging } from '@ds/messaging';
import { url as amqpUrl, recordingLogger } from '@ds/messaging/testing/broker.ts';
import { startReceiver } from '@ds/telemetry/testing/receiver.ts';
import { beforeAll, expect, it, onTestFinished, vi } from 'vitest';
import { bytes, databaseUrl, inspector, migrate, newId } from './testing/database.ts';

beforeAll(migrate);
const wait = { timeout: 60_000 };

it('exports traces, metrics and logs without the emails it writes or what is in them', async () => {
  const receiver = await startReceiver();
  const broker = await ownKafka();
  const db = await inspector();
  await broker.start();
  const server = spawn('node', [fileURLToPath(new URL('./server.ts', import.meta.url))], {
    env: {
      ...process.env,
      ...receiver.env,
      AMQP_URL: amqpUrl,
      NOTIFICATION_DATABASE_URL: databaseUrl,
      KAFKA_BROKERS: broker.servers.join(),
      WEB_URL: 'http://app.localhost:8090',
      PORT: String(18_000 + Math.floor(Math.random() * 1000)),
    },
  });
  let output = '';
  server.stdout.on('data', (chunk) => {
    output += chunk;
  });
  const exit = once(server, 'exit');
  onTestFinished(() => void server.kill('SIGKILL'));
  const messaging = connectMessaging({ url: amqpUrl, logger: recordingLogger().logger });
  try {
    const userId = newId();
    const email = `grace.${userId.slice(-12)}@example.com`;
    const name = `Grace ${userId.slice(-12)}`;
    const token = 'Tk0_-'.padEnd(43, 'v');
    await db.rows('INSERT INTO contacts (user_id, name, email) VALUES (?, ?, ?)', [
      bytes(userId),
      name,
      email,
    ]);
    const kafka = testTopic(broker.servers);
    await vi.waitFor(
      () => kafka.send([userRegistered(userId)], 'identity.user.registered.v1'),
      wait,
    );
    const expiresAt = { seconds: BigInt(Math.floor(Date.now() / 1000) + 600) };
    await messaging.rpcAsyncRequest('notification:send-recovery', {
      userId,
      rescueToken: token,
      expiresAt,
    });
    await vi.waitFor(() => expect(output).toContain(token), wait);
    await vi.waitFor(() => expect(output.match(/smtp-emulator/g)).toHaveLength(2), wait);
    server.kill('SIGTERM');
    expect((await exit)[0]).toBe(0);

    const spans = receiver.spans().map((span) => span.name);
    expect(spans).toEqual(
      expect.arrayContaining([
        'process identity.user.registered.v1',
        'process notification:send-recovery',
        'SELECT contacts',
        'INSERT notifications',
      ]),
    );
    expect(receiver.metrics().map((point) => point.name)).toContain('ds.messages.processed');
    expect(receiver.logs().map((log) => log.body)).toContain('service started');
    expect(receiver.text()).not.toContain('smtp-emulator');
    for (const secret of [token, email, name]) expect(receiver.text()).not.toContain(secret);
  } finally {
    server.kill('SIGKILL');
    await messaging.close();
    broker.remove();
    await db.close();
    await receiver.close();
  }
}, 120_000);
