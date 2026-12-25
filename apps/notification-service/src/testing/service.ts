import { fromBinary } from '@bufbuild/protobuf';
import type { Messaging } from '@ds/messaging';
import { testBroker } from '@ds/messaging/testing/broker.ts';
import { commandSchema } from '@ds/rpc';
import { pino } from 'pino';
import { expect, vi } from 'vitest';
import { consumeCommands } from '../commands.ts';
import { closePool, createPool } from '../database/pool.ts';
import type { Mailer } from '../notifications/application/ports.ts';
import { smtpEmulator } from '../notifications/infrastructure/smtp-emulator.ts';
import { databaseUrl, inspector } from './database.ts';

interface Setup {
  url?: string;
  /** Lets a test stand between the service and the broker. */
  wrap?: (messaging: Messaging) => Messaging;
  mailer?: Mailer;
}

/** The service's consumer over real MySQL and RabbitMQ, and what auth-service would see. */
export async function testService({ url = databaseUrl, wrap = (m) => m, mailer }: Setup = {}) {
  /** The lines the SMTP emulator writes to stdout: not logs. */
  const emails: string[] = [];
  const broker = await testBroker();
  const db = await inspector();
  const lines: string[] = [];
  const logger = pino(
    { base: { service: 'notification-service' } },
    {
      write: (line: string) => lines.push(line),
    },
  );
  const pool = createPool(url);
  const messaging = broker.connect();
  consumeCommands({
    pool,
    messaging: wrap(messaging),
    logger,
    webUrl: 'http://app.localhost:8090',
    mailer: mailer ?? smtpEmulator((line) => emails.push(line)),
  });
  const auth = broker.connect();

  const reply = () =>
    vi.waitFor(
      async () => {
        const message = await broker.get(broker.queue('auth'));
        if (!message) expect.unreachable('no reply yet');
        const type = message.type as 'auth:contact-created' | 'auth:contact-rejected';
        const body = fromBinary(commandSchema(type), message.rawBody);
        return { id: message.messageId, type, body };
      },
      { timeout: 10_000 },
    );
  /** Resolves once the service has acknowledged everything it was sent. */
  const settled = () =>
    vi.waitFor(
      async () => {
        for (const suffix of ['', '.retry.1s', '.retry.5s', '.retry.30s']) {
          expect(await broker.count(broker.queue('notification', suffix))).toBe(0);
        }
      },
      { timeout: 10_000 },
    );
  const close = async () => {
    await broker.close();
    await closePool(pool);
    await db.close();
  };
  return {
    broker,
    db,
    pool,
    auth,
    emails,
    reply,
    settled,
    logs: () => [...lines, ...broker.lines],
    close,
  };
}
