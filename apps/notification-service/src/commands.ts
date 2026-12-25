import type { Messaging } from '@ds/messaging';
import type { Logger } from 'pino';
import { registerContacts } from './contacts/module.ts';
import type { Pool } from './database/pool.ts';
import type { Mailer } from './notifications/application/ports.ts';
import { registerRecovery } from './notifications/module.ts';

/** Only one consumer can take the service's queue, so every context's commands meet here. */
export function consumeCommands(dependencies: {
  pool: Pool;
  messaging: Messaging;
  logger: Logger;
  webUrl: string;
  mailer: Mailer;
}) {
  const { pool, messaging, logger } = dependencies;
  const handlers = {
    ...registerContacts({ pool, messaging, logger }),
    ...registerRecovery(dependencies),
  };
  // The compensation of a failed signup: giving it up would leave a name and an email stored.
  messaging.consume('notification', handlers, {
    neverDeadLetter: ['notification:delete-contact'],
  });
}
