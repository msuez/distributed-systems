import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { type AddressInfo, createServer, type Socket } from 'node:net';
import { fileURLToPath } from 'node:url';
import { testTopic, userRegistered } from '@ds/events/testing/kafka.ts';
import { ownKafka } from '@ds/events/testing/own-kafka.ts';
import { url as amqpUrl } from '@ds/messaging/testing/broker.ts';
import { beforeAll, describe, expect, it, onTestFinished, vi } from 'vitest';
import { bytes, databaseUrl, inspector, migrate, newId } from './testing/database.ts';

beforeAll(migrate);
const wait = { timeout: 60_000 };

function run(kafkaBrokers: string) {
  const port = 17_000 + Math.floor(Math.random() * 1000);
  const server = spawn('node', [fileURLToPath(new URL('./server.ts', import.meta.url))], {
    env: {
      ...process.env,
      AMQP_URL: amqpUrl,
      NOTIFICATION_DATABASE_URL: databaseUrl,
      KAFKA_BROKERS: kafkaBrokers,
      WEB_URL: 'http://app.localhost:8090',
      PORT: String(port),
    },
  });
  let output = '';
  for (const stream of [server.stdout, server.stderr]) {
    stream.on('data', (chunk) => {
      output += chunk;
    });
  }
  const ready = () =>
    vi.waitFor(
      async () => expect((await fetch(`http://127.0.0.1:${port}/readyz`)).status).toBe(200),
      wait,
    );
  const exit = once(server, 'exit');
  // Also when the test times out, which skips its own cleanup.
  onTestFinished(() => void server.kill('SIGKILL'));
  return { server, ready, exit, output: () => output };
}

describe('the process with Kafka', () => {
  it('writes the welcome email, never the address, and stops with the broker gone', async () => {
    // A broker of its own: the real topic and group are not shared with anything else.
    const broker = await ownKafka();
    const db = await inspector();
    await broker.start();
    const service = run(broker.servers.join());
    try {
      const userId = newId();
      const address = `grace.${userId.slice(-12)}@example.com`;
      await db.rows('INSERT INTO contacts (user_id, name, email) VALUES (?, ?, ?)', [
        bytes(userId),
        'Grace "G"\n<b>Hopper</b>',
        address,
      ]);
      await service.ready();
      const kafka = testTopic(broker.servers);
      await vi.waitFor(
        () => kafka.send([userRegistered(userId)], 'identity.user.registered.v1'),
        wait,
      );
      await vi.waitFor(() => expect(service.output()).toContain('smtp-emulator'), wait);

      const line = service
        .output()
        .split('\n')
        .find((candidate) => candidate.includes('smtp-emulator'));
      expect(JSON.parse(line ?? '')).toMatchObject({ to: 'g***@example.com' });
      expect(JSON.parse(line ?? '').text).toContain('Hello Grace "G"\n<b>Hopper</b>,');
      broker.stop();
      await vi.waitFor(() => expect(service.output()).toMatch(/kafka/), wait);
      const start = Date.now();
      service.server.kill('SIGTERM');
      expect((await service.exit)[0]).toBe(0);
      expect(Date.now() - start).toBeLessThan(20_000);
      expect(service.output()).not.toContain(address);
    } finally {
      service.server.kill('SIGKILL');
      broker.remove();
      await db.close();
    }
  }, 120_000);

  it.each(['refuses connections', 'never answers'])(
    'is ready, and stops in bounded time, while the broker %s',
    async (how) => {
      const sockets = new Set<Socket>();
      const silent = createServer((socket) => sockets.add(socket));
      await new Promise<void>((resolve) => silent.listen(0, '127.0.0.1', resolve));
      const { port } = silent.address() as AddressInfo;
      if (how === 'refuses connections') silent.close();
      const service = run(`127.0.0.1:${port}`);
      try {
        await service.ready();
        await vi.waitFor(
          () => expect(sockets.size > 0 || how !== 'never answers').toBe(true),
          wait,
        );
        const start = Date.now();
        service.server.kill('SIGTERM');
        expect((await service.exit)[0]).toBe(0);
        expect(Date.now() - start).toBeLessThan(20_000);
      } finally {
        service.server.kill('SIGKILL');
        for (const socket of sockets) socket.destroy();
        silent.close();
      }
    },
    60_000,
  );
});
