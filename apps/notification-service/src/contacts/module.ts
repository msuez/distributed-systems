import { setInterval } from 'node:timers';
import type { Messaging } from '@ds/messaging';
import type { Logger } from 'pino';
import type { Pool } from '../database/pool.ts';
import { createContact } from './application/create-contact.ts';
import { deleteContact } from './application/delete-contact.ts';
import { purgeInbox } from './application/purge-inbox.ts';
import { brokerReplies } from './infrastructure/broker-replies.ts';
import { mysqlUnitOfWork } from './infrastructure/mysql-unit-of-work.ts';
import { commandHandlers } from './presentation/command-handlers.ts';

const PURGE_EVERY_MS = 60 * 60 * 1000;

/** Wires the context: starts cleaning its inbox and returns the handlers of its commands. */
export function registerContacts(dependencies: {
  pool: Pool;
  messaging: Messaging;
  logger: Logger;
}) {
  const { pool, messaging, logger } = dependencies;
  const work = mysqlUnitOfWork(pool);
  const create = createContact(work, brokerReplies(messaging));
  const purge = purgeInbox(work);
  const cleanUp = () =>
    purge().catch((error: Error) => logger.warn({ errorName: error.name }, 'inbox cleanup failed'));
  setInterval(cleanUp, PURGE_EVERY_MS).unref();
  return commandHandlers({ create, erase: deleteContact(work) });
}
