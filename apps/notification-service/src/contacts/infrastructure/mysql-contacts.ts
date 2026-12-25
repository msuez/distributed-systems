import type { RowDataPacket } from 'mysql2/promise';
import type { Query } from '../../database/transaction.ts';
import { toBytes } from '../../database/uuid.ts';
import type { Contacts } from '../domain/contacts.ts';

const DUPLICATE = 1062;

export const mysqlContacts = (query: Query): Contacts => ({
  async add({ userId, name, email }) {
    const id = toBytes(userId);
    try {
      await query('INSERT INTO contacts (user_id, name, email) VALUES (?, ?, ?)', [
        id,
        name,
        email,
      ]);
      return 'created';
    } catch (error) {
      if ((error as { errno?: number }).errno !== DUPLICATE) throw error;
    }
    const sql = 'SELECT deleted_at FROM contacts WHERE user_id = ?';
    const [row] = await query<RowDataPacket[]>(sql, [id]);
    return row?.deleted_at ? 'deleted' : 'exists';
  },

  async erase(userId) {
    await query(
      `INSERT INTO contacts (user_id, deleted_at) VALUES (?, NOW(3))
       ON DUPLICATE KEY UPDATE name = NULL, email = NULL, deleted_at = COALESCE(deleted_at, NOW(3))`,
      [toBytes(userId)],
    );
  },
});
