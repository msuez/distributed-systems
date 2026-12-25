import { startSession } from '@ds/telemetry/testing/session.ts';
import { trace } from '@opentelemetry/api';
import { afterEach, beforeEach, expect, it } from 'vitest';
import type { Pool } from './pool.ts';
import { transaction } from './transaction.ts';

let session: Awaited<ReturnType<typeof startSession>>;
beforeEach(async () => {
  session = await startSession();
});
afterEach(() => session.close());

/** A server that answers every statement, except inserts: those repeat a key. */
const pool = {
  getConnection: async () => ({
    query: async () => [[]],
    execute: async ({ sql }: { sql: string }) => {
      if (!sql.startsWith('INSERT')) return [[]];
      const error = new Error("Duplicate entry 'ada@example.com'");
      throw Object.assign(error, { code: 'ER_DUP_ENTRY', sqlState: '23000' });
    },
    release: () => {},
  }),
} as unknown as Pool;

const select = 'SELECT name, email FROM contacts WHERE user_id = ?';
const insert = 'INSERT INTO contacts (user_id, name, email) VALUES (?, ?, ?)';
const statements = () =>
  transaction(pool, async (query) => {
    await query(select, ['ada@example.com']);
    await query(insert, ['id', 'Ada', 'ada@example.com']).catch(() => {});
  });

it('has a span per statement, with placeholders and never values', async () => {
  await trace.getTracer('test').startActiveSpan('job', async (span) => {
    await statements();
    span.end();
  });
  await session.flush();

  const spans = session.spans().filter((span) => span.kind === 3);
  expect(spans.map((s) => [s.name, s.status, s.attributes])).toEqual([
    ['SELECT contacts', 0, { 'db.system.name': 'mysql', 'db.query.text': select }],
    [
      'INSERT contacts',
      2,
      { 'db.system.name': 'mysql', 'db.query.text': insert, 'error.type': 'ER_DUP_ENTRY' },
    ],
  ]);
  expect(session.text()).not.toMatch(/example\.com|Ada/);
});

it('starts no trace of its own for background statements', async () => {
  await statements();
  await session.flush();
  expect(session.spans()).toEqual([]);
});
