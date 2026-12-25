import { setTimeout as sleep } from 'node:timers/promises';
import type { PoolConnection, QueryResult } from 'mysql2/promise';
import { acquire, discard, type Pool } from './pool.ts';
import { traced } from './traced.ts';
import { within } from './within.ts';

const STATEMENT_MS = 3000;
// Over everything an attempt sends: preparing a statement has no timer in mysql2.
const ATTEMPT_MS = 5000;
const ATTEMPTS = 5;
// Deadlock victim: nothing was written and the same steps may well succeed. A lock wait timeout is
// not run again here, since it has already waited: whoever called retries later.
const DEADLOCK = 1213;

/** Runs one prepared statement inside the transaction. */
export type Query = <T extends QueryResult>(
  sql: string,
  values: (Buffer | string | null)[],
) => Promise<T>;

const errnoOf = (error: unknown) => (error as { errno?: number }).errno;
/** Errors the server sent carry an SQL state. Those made up by the client do not. */
const answeredByServer = (error: unknown) =>
  typeof (error as { sqlState?: unknown }).sqlState === 'string';

async function attempt<T>(connection: PoolConnection, work: (query: Query) => Promise<T>) {
  const query: Query = async <R extends QueryResult>(
    sql: string,
    values: (Buffer | string | null)[],
  ) =>
    traced(
      sql,
      async () => (await connection.execute<R>({ sql, timeout: STATEMENT_MS }, values))[0],
    );
  // Shorter than the statement timeout, so that the server is the one to give up on a lock.
  await connection.query({
    sql: 'SET SESSION innodb_lock_wait_timeout = 2',
    timeout: STATEMENT_MS,
  });
  // Each statement sees what others committed, and takes fewer gap locks.
  await connection.query({
    sql: 'SET TRANSACTION ISOLATION LEVEL READ COMMITTED',
    timeout: STATEMENT_MS,
  });
  await connection.query({ sql: 'START TRANSACTION', timeout: STATEMENT_MS });
  const result = await work(query);
  await connection.query({ sql: 'COMMIT', timeout: STATEMENT_MS });
  return result;
}

/** One attempt, on a connection that goes back to the pool only if it is known to be usable. */
async function onConnection<T>(pool: Pool, work: (query: Query) => Promise<T>) {
  const connection = await acquire(pool);
  let usable = false;
  try {
    const result = await within(ATTEMPT_MS, 'transaction', attempt(connection, work));
    usable = true;
    return result;
  } catch (error) {
    // After anything but an answer from the server, a command may still be first in this
    // connection's queue, and a ROLLBACK would wait behind it for ever.
    if (answeredByServer(error)) {
      const rollback = connection.query({ sql: 'ROLLBACK', timeout: STATEMENT_MS });
      usable = await within(STATEMENT_MS, 'rollback', rollback).then(
        () => true,
        () => false,
      );
    }
    throw error;
  } finally {
    if (usable) connection.release();
    else discard(connection);
  }
}

/** All of `work` commits, or none of it. It may run more than once, so it only touches the database. */
export async function transaction<T>(pool: Pool, work: (query: Query) => Promise<T>): Promise<T> {
  for (let tries = 1; ; tries++) {
    try {
      return await onConnection(pool, work);
    } catch (error) {
      if (tries === ATTEMPTS || errnoOf(error) !== DEADLOCK) throw error;
      await sleep(Math.random() * 20 * tries);
    }
  }
}
