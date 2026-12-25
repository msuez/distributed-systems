import { execFileSync } from 'node:child_process';
import { randomUUIDv7 } from 'node:crypto';
import { fileURLToPath } from 'node:url';
import mysql, { type RowDataPacket } from 'mysql2/promise';

export const databaseUrl =
  process.env.NOTIFICATION_DATABASE_URL ??
  'mysql://notification:local-only@127.0.0.1:53306/notification';

export function migrate() {
  const migrations = fileURLToPath(new URL('../../migrations', import.meta.url));
  const args = ['--url', databaseUrl, '--migrations-dir', migrations, '--no-dump-schema', 'up'];
  execFileSync('dbmate', args, { stdio: 'pipe' });
}

export const bytes = (uuid: string) => Buffer.from(uuid.replaceAll('-', ''), 'hex');
export const newId = () => randomUUIDv7();

/** A connection of its own, to look at what the service wrote. */
export async function inspector() {
  const connection = await mysql.createConnection(databaseUrl);
  const rows = async (sql: string, values: (Buffer | string)[] = []) =>
    (await connection.query<RowDataPacket[]>(sql, values))[0];
  const contact = async (userId: string) =>
    (await rows('SELECT name, email, deleted_at FROM contacts WHERE user_id = ?', [bytes(userId)]))
      .map((row) => ({ name: row.name, email: row.email, deleted: row.deleted_at !== null }))
      .at(0);
  const inbox = async (messageId: string) =>
    (await rows('SELECT reply_id FROM inbox WHERE message_id = ?', [bytes(messageId)])).at(0);
  return { rows, contact, inbox, close: () => connection.end() };
}
