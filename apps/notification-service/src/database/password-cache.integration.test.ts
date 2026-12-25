import request from 'supertest';
import { afterAll, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { createApp } from '../app.ts';
import { ownMysql } from '../testing/mysql-server.ts';
import { closePool, createPool, type Pool, ping } from './pool.ts';
import { transaction } from './transaction.ts';

let mysql: Awaited<ReturnType<typeof ownMysql>>;
let pool: Pool;

beforeAll(async () => {
  mysql = await ownMysql();
}, 120_000);
afterAll(async () => {
  if (pool) await closePool(pool);
  mysql?.remove();
});
beforeEach(async () => {
  if (pool) await closePool(pool);
  mysql.forgetPasswords();
  pool = createPool(mysql.url);
});

const one = () => transaction(pool, (query) => query('SELECT 1 AS one', []));

describe('a MySQL that has forgotten its cached passwords', () => {
  it('accepts the pool, and readiness passes', async () => {
    await request(createApp(() => ping(pool)))
      .get('/readyz')
      .expect(200);
  });

  it('accepts the connections that replace lost ones', async () => {
    await one();
    mysql.killConnections();
    mysql.forgetPasswords();
    await vi.waitFor(async () => expect(await one()).toEqual([{ one: 1 }]), { timeout: 10_000 });
  });

  it('answers queries again after a restart', async () => {
    await one();
    await mysql.restart();
    await vi.waitFor(async () => expect(await one()).toEqual([{ one: 1 }]), { timeout: 10_000 });
  }, 90_000);

  it('still cuts off a statement that takes too long', async () => {
    const start = Date.now();
    const slow = transaction(pool, (query) => query('SELECT SLEEP(5)', []));
    await expect(slow).rejects.toMatchObject({ code: 'PROTOCOL_SEQUENCE_TIMEOUT' });
    expect(Date.now() - start).toBeLessThan(7000);
    expect(await one()).toEqual([{ one: 1 }]);
  });
});
