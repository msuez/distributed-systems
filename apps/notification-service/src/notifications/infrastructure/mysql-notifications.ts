import type { RowDataPacket } from 'mysql2/promise';
import type { Pool } from '../../database/pool.ts';
import { transaction } from '../../database/transaction.ts';
import { toBytes } from '../../database/uuid.ts';
import type { Notifications } from '../application/ports.ts';

export const mysqlNotifications = (pool: Pool): Notifications => ({
  async exists(messageId) {
    const sql = 'SELECT 1 FROM notifications WHERE id = ?';
    const rows = await transaction(pool, (query) =>
      query<RowDataPacket[]>(sql, [toBytes(messageId)]),
    );
    return rows.length > 0;
  },

  async record({ id, userId, kind }) {
    // Two deliveries of one event can both get this far.
    const sql = `INSERT INTO notifications (id, user_id, kind, sent_at) VALUES (?, ?, ?, NOW(3))
                 ON DUPLICATE KEY UPDATE id = id`;
    await transaction(pool, (query) => query(sql, [toBytes(id), toBytes(userId), kind]));
  },
});
