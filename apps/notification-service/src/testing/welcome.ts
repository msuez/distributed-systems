import type { Consumption } from '@ds/events';
import { brokers, testTopic, userRegistered } from '@ds/events/testing/kafka.ts';
import { recordingLogger } from '@ds/events/testing/logger.ts';
import { afterAll, afterEach, beforeAll, beforeEach } from 'vitest';
import { closePool, createPool } from '../database/pool.ts';
import type { Mailer } from '../notifications/application/ports.ts';
import { smtpEmulator } from '../notifications/infrastructure/smtp-emulator.ts';
import { registerNotifications } from '../notifications/module.ts';
import { bytes, databaseUrl, inspector, migrate, newId } from './database.ts';

/** The notifications context over real MySQL and Kafka, with a topic of its own for each test. */
export function welcomeSuite() {
  let db: Awaited<ReturnType<typeof inspector>>;
  let kafka: ReturnType<typeof testTopic>;
  const running: Consumption[] = [];
  const pools: ReturnType<typeof createPool>[] = [];
  const emails: { messageId: string; to: string; text: string }[] = [];
  const { logger, lines: logs } = recordingLogger();

  beforeAll(async () => {
    migrate();
    db = await inspector();
  });
  afterAll(() => db.close());
  beforeEach(async () => {
    kafka = testTopic();
    await kafka.createTopic();
    emails.length = 0;
    logs.length = 0;
  });
  afterEach(async () => {
    for (const consumption of running.splice(0)) await consumption.close();
    for (const pool of pools.splice(0)) await closePool(pool);
    await kafka.cleanUp();
  });

  const emulator = smtpEmulator((line) => emails.push(JSON.parse(line)));

  function service({ url = databaseUrl, mailer = emulator as Mailer } = {}) {
    const pool = createPool(url);
    pools.push(pool);
    const consumption = registerNotifications({
      pool,
      brokers,
      webUrl: 'http://app.localhost:8090',
      logger,
      mailer,
      testing: {
        group: kafka.group,
        topicName: () => kafka.topic,
        retryDelaysMs: [100],
        giveUpAfterMs: 120_000,
        sessionTimeoutMs: 6000,
        heartbeatIntervalMs: 500,
      },
    });
    running.push(consumption);
    return consumption;
  }

  async function contact(name = 'Ada Lovelace', deleted = false) {
    const userId = newId();
    const email = `ada.${userId.slice(-12)}@example.com`;
    const id = bytes(userId);
    if (deleted) {
      await db.rows('INSERT INTO contacts (user_id, deleted_at) VALUES (?, NOW(3))', [id]);
    } else {
      const sql = 'INSERT INTO contacts (user_id, name, email) VALUES (?, ?, ?)';
      await db.rows(sql, [id, name, email]);
    }
    return { userId, email };
  }

  const recorded = async (messageId: string) =>
    db.rows('SELECT user_id, kind, sent_at FROM notifications WHERE id = ?', [bytes(messageId)]);

  /** Resolves once everything sent to partition 0 is committed. */
  const handled = (count: number) => kafka.waitCommitted([count, -1, -1]);

  const event = (userId: string, messageId = newId()) => ({
    ...userRegistered(userId, messageId),
    partition: 0,
  });

  return {
    emails,
    logs,
    emulator,
    service,
    contact,
    recorded,
    handled,
    event,
    db: () => db,
    kafka: () => kafka,
  };
}
