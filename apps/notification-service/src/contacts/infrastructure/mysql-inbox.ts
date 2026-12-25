import type { ResultSetHeader, RowDataPacket } from 'mysql2/promise';
import type { Query } from '../../database/transaction.ts';
import { fromBytes, toBytes } from '../../database/uuid.ts';
import type { Inbox, Reply } from '../application/ports.ts';

const DUPLICATE = 1062;

export const mysqlInbox = (query: Query): Inbox => ({
  async claim(messageId) {
    try {
      // Waits while another transaction holds the same id, then fails if it committed.
      await query('INSERT INTO inbox (message_id) VALUES (?)', [toBytes(messageId)]);
      return true;
    } catch (error) {
      if ((error as { errno?: number }).errno !== DUPLICATE) throw error;
      return false;
    }
  },

  async record(messageId, { id, key, payload }) {
    const sql =
      'UPDATE inbox SET reply_id = ?, reply_key = ?, reply_payload = ? WHERE message_id = ?';
    await query(sql, [toBytes(id), key, JSON.stringify(payload), toBytes(messageId)]);
  },

  async replyTo(messageId) {
    const sql = 'SELECT reply_id, reply_key, reply_payload FROM inbox WHERE message_id = ?';
    const [row] = await query<RowDataPacket[]>(sql, [toBytes(messageId)]);
    if (!row?.reply_id) return undefined;
    return { id: fromBytes(row.reply_id), key: row.reply_key, payload: row.reply_payload } as Reply;
  },

  async purgeBefore(messageId) {
    const sql = 'DELETE FROM inbox WHERE message_id < ? LIMIT 1000';
    return (await query<ResultSetHeader>(sql, [toBytes(messageId)])).affectedRows;
  },
});
