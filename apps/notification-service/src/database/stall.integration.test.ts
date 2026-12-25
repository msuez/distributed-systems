import { proxyTo } from '@ds/messaging/testing/proxy.ts';
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { bytes, databaseUrl, migrate, newId } from '../testing/database.ts';
import { closePool, createPool, type Pool } from './pool.ts';
import { transaction } from './transaction.ts';

let proxy: Awaited<ReturnType<typeof proxyTo>>;
let pool: Pool;

beforeAll(migrate);
beforeEach(async () => {
  proxy = await proxyTo(databaseUrl);
  pool = createPool(proxy.url);
});
afterEach(async () => {
  await proxy.close();
  await closePool(pool);
});

const one = () => transaction(pool, (query) => query('SELECT 1 AS one', []));

/** Ten transactions, so ten connections, which go silent once all of them are inside. */
function pinAll(statement: string) {
  let inside = 0;
  let open = () => {};
  const all = new Promise<void>((resolve) => {
    open = resolve;
  });
  return Array.from({ length: 10 }, () =>
    transaction(pool, async (query) => {
      if (++inside === 10) {
        proxy.goSilent();
        open();
      }
      await all;
      await query(statement, []);
    }),
  );
}

describe('a MySQL that goes silent without closing', () => {
  it('pins no connection: every one is given up and new ones work once it answers', async () => {
    const start = Date.now();
    // Never prepared before, so the statement hangs while preparing, which has no timer of its own.
    const results = await Promise.allSettled(pinAll(`SELECT ${Date.now()} AS unprepared`));

    expect(results.map((result) => result.status)).toEqual(Array(10).fill('rejected'));
    expect(Date.now() - start).toBeLessThan(8000);
    proxy.speak();
    await expect(one()).resolves.toEqual([{ one: 1 }]);
  });

  it('does not stop the pool from closing, with a statement still running', async () => {
    await one();
    proxy.goSilent();
    const hanging = one().catch(() => 'rejected');
    await vi.waitFor(() => expect(proxy.swallowed()).toBeGreaterThan(0), { timeout: 10_000 });
    const start = Date.now();
    await closePool(pool);

    expect(Date.now() - start).toBeLessThan(5000);
    await expect(hanging).resolves.toBe('rejected');
  });
});

describe('a row lock held by someone else', () => {
  it('fails the statement in about 3 s and leaves the pool usable', async () => {
    const userId = bytes(newId());
    await transaction(pool, (query) =>
      query('INSERT INTO contacts (user_id) VALUES (?)', [userId]),
    );
    const lock = 'SELECT 1 FROM contacts WHERE user_id = ? FOR UPDATE';
    let release = () => {};
    let held = () => {};
    const locked = new Promise<void>((resolve) => {
      held = resolve;
    });
    const holder = transaction(pool, async (query) => {
      await query(lock, [userId]);
      held();
      await new Promise<void>((resolve) => {
        release = resolve;
      });
    });
    await locked;
    const start = Date.now();
    await expect(transaction(pool, (query) => query(lock, [userId]))).rejects.toThrow();

    expect(Date.now() - start).toBeLessThan(4500);
    release();
    await holder;
    await expect(one()).resolves.toEqual([{ one: 1 }]);
  });
});
