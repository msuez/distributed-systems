import { proxyTo } from '@ds/messaging/testing/proxy.ts';
import { afterEach, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { closePool, createPool, type Pool } from '../database/pool.ts';
import { transaction } from '../database/transaction.ts';
import { bytes, databaseUrl, inspector, migrate, newId } from '../testing/database.ts';
import { createContact } from './application/create-contact.ts';
import { deleteContact } from './application/delete-contact.ts';
import type { UnitOfWork } from './application/ports.ts';
import { purgeInbox } from './application/purge-inbox.ts';
import { mysqlUnitOfWork } from './infrastructure/mysql-unit-of-work.ts';

let pool: Pool;
let db: Awaited<ReturnType<typeof inspector>>;
let work: UnitOfWork;
const replies = { send: async () => {} };
const contact = (userId: string) => ({ userId, name: 'Ada', email: 'ada@example.com' });

beforeAll(migrate);
beforeEach(async () => {
  pool = createPool(databaseUrl);
  db = await inspector();
  work = mysqlUnitOfWork(pool);
});
afterEach(async () => {
  await closePool(pool);
  await db.close();
});

describe('effect and inbox row', () => {
  it('are written together or not at all', async () => {
    const failing: UnitOfWork = {
      run: (steps) =>
        work.run((tx) =>
          steps({
            ...tx,
            inbox: {
              ...tx.inbox,
              record: async () => {
                throw new Error('disk full');
              },
            },
          }),
        ),
    };
    const userId = newId();
    const messageId = newId();
    const create = createContact(failing, replies);

    await expect(create({ messageId, ...contact(userId) })).rejects.toThrow('disk full');
    expect(await db.contact(userId)).toBeUndefined();
    expect(await db.inbox(messageId)).toBeUndefined();
  });
});

describe('concurrency', () => {
  it('keeps one effect for 20 simultaneous runs of one message, and for create against delete', async () => {
    const create = createContact(work, replies);
    const erase = deleteContact(work);
    for (let round = 0; round < 5; round++) {
      const userId = newId();
      const messageId = newId();
      const same = Array.from({ length: 20 }, () => create({ messageId, ...contact(userId) }));
      await Promise.all(same);
      await Promise.all([
        ...Array.from({ length: 10 }, () => create({ messageId: newId(), ...contact(userId) })),
        ...Array.from({ length: 10 }, () => erase({ messageId: newId(), userId })),
      ]);
      expect(await db.contact(userId)).toEqual({ name: null, email: null, deleted: true });
    }
  });

  it('runs a transaction again when MySQL picks it as a deadlock victim', async () => {
    const [first, second] = [newId(), newId()];
    const erase = deleteContact(work);
    await erase({ messageId: newId(), userId: first });
    await erase({ messageId: newId(), userId: second });
    let arrived = 0;
    let open = () => {};
    const bothHoldOne = new Promise<void>((resolve) => {
      open = resolve;
    });
    let runs = 0;
    const lock = (a: string, b: string) =>
      transaction(pool, async (query) => {
        runs++;
        const sql = 'SELECT 1 FROM contacts WHERE user_id = ? FOR UPDATE';
        await query(sql, [bytes(a)]);
        if (++arrived === 2) open();
        await bothHoldOne;
        await query(sql, [bytes(b)]);
      });

    await Promise.all([lock(first, second), lock(second, first)]);
    expect(runs).toBe(3);
  });
});

describe('MySQL down', () => {
  it('fails fast and works again once it is back', async () => {
    const proxy = await proxyTo(databaseUrl);
    const tunneled = createPool(proxy.url);
    const create = createContact(mysqlUnitOfWork(tunneled), replies);
    const userId = newId();
    const command = { messageId: newId(), ...contact(userId) };
    await create({ messageId: newId(), ...contact(newId()) });

    const down = proxy.cut(1000);
    const start = Date.now();
    await expect(create(command)).rejects.toThrow();
    expect(Date.now() - start).toBeLessThan(5000);
    await down;
    await create(command);
    expect(await db.contact(userId)).toMatchObject({ name: 'Ada' });
    await closePool(tunneled);
    await proxy.close();
  });
});

describe('inbox cleanup', () => {
  it('removes only rows of messages created over 7 days ago', async () => {
    const at = (daysAgo: number) => {
      const time = (Date.now() - daysAgo * 86_400_000).toString(16).padStart(12, '0');
      return `${time.slice(0, 8)}-${time.slice(8)}-${newId().slice(14)}`;
    };
    const old = at(8);
    const recent = at(6);
    const erase = deleteContact(work);
    await erase({ messageId: old, userId: newId() });
    await erase({ messageId: recent, userId: newId() });

    await purgeInbox(work)();
    expect(await db.inbox(old)).toBeUndefined();
    expect(await db.inbox(recent)).toBeDefined();
  });
});

describe('indexes', () => {
  it.each([
    ['SELECT deleted_at FROM contacts WHERE user_id = ?'],
    ['SELECT reply_id, reply_key, reply_payload FROM inbox WHERE message_id = ?'],
    ['DELETE FROM inbox WHERE message_id < ? LIMIT 1000'],
  ])('serve %s from the primary key', async (sql) => {
    const plan = await db.rows(`EXPLAIN ${sql}`, [bytes('00000000-0000-7000-8000-000000000000')]);
    expect(plan[0]?.key ?? plan[0]?.Extra).toMatch(/PRIMARY|no matching row|Impossible/i);
  });
});
