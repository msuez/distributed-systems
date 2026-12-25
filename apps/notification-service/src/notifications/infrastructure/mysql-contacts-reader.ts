import type { RowDataPacket } from 'mysql2/promise';
import type { Pool } from '../../database/pool.ts';
import { transaction } from '../../database/transaction.ts';
import { toBytes } from '../../database/uuid.ts';
import type { Contacts } from '../application/ports.ts';

export const mysqlContactsReader = (pool: Pool): Contacts => ({
  async find(userId) {
    const sql = 'SELECT name, email FROM contacts WHERE user_id = ? AND deleted_at IS NULL';
    const [row] = await transaction(pool, (query) =>
      query<RowDataPacket[]>(sql, [toBytes(userId)]),
    );
    return row && { name: row.name, email: row.email };
  },
});
