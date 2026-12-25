import type { Pool } from '../../database/pool.ts';
import { transaction } from '../../database/transaction.ts';
import type { UnitOfWork } from '../application/ports.ts';
import { mysqlContacts } from './mysql-contacts.ts';
import { mysqlInbox } from './mysql-inbox.ts';

export const mysqlUnitOfWork = (pool: Pool): UnitOfWork => ({
  run: (steps) =>
    transaction(pool, (query) =>
      steps({ contacts: mysqlContacts(query), inbox: mysqlInbox(query) }),
    ),
});
