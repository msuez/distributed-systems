import { type ConsumeOptions, type Consumption, consume, type Logger } from '@ds/events';
import type { Pool } from '../database/pool.ts';
import type { Mailer } from './application/ports.ts';
import { sendWelcome } from './application/send-welcome.ts';
import { mysqlContactsReader } from './infrastructure/mysql-contacts-reader.ts';
import { mysqlNotifications } from './infrastructure/mysql-notifications.ts';
import { eventHandlers } from './presentation/event-handlers.ts';

/** Wires the context: starts consuming the events it notifies about. */
export function registerNotifications(dependencies: {
  pool: Pool;
  brokers: string[];
  webUrl: string;
  logger: Logger;
  mailer: Mailer;
  /** Tests only: a group and topics of their own, and shorter waits. */
  testing?: ConsumeOptions['testing'] & { group?: string };
}): Consumption {
  const { pool, brokers, webUrl, logger, mailer, testing } = dependencies;
  const welcome = sendWelcome({
    contacts: mysqlContactsReader(pool),
    notifications: mysqlNotifications(pool),
    mailer,
    webUrl,
  });
  return consume(testing?.group ?? 'notification-service', eventHandlers(welcome, logger), {
    brokers,
    logger,
    ...(testing && { testing }),
  });
}
