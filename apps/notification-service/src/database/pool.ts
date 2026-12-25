import type { Socket } from 'node:net';
import mysql, { type PoolConnection } from 'mysql2/promise';
import { within } from './within.ts';

const WAIT_MS = 3000;

export type Pool = mysql.Pool;

/** The open sockets of each pool, to destroy what a silent server never closes. */
const sockets = new WeakMap<Pool, Set<Socket>>();
// Not in mysql2's types: the socket under a connection.
const socketOf = (connection: unknown) => (connection as { stream: Socket }).stream;

export function createPool(url: string): Pool {
  const pool = mysql.createPool({
    uri: url,
    connectionLimit: 10,
    queueLimit: 100,
    connectTimeout: WAIT_MS,
    enableKeepAlive: true,
    // MySQL forgets cached passwords when it restarts, and then accepts a password only over TLS.
    // The certificate is not verified because the server signs its own: this protects the login
    // from being read, not from a server that impersonates MySQL. It is set here and not in the URL
    // because dbmate reads the same URL.
    ssl: { rejectUnauthorized: false },
  });
  const open = new Set<Socket>();
  sockets.set(pool, open);
  pool.on('connection', (connection) => {
    const socket = socketOf(connection);
    open.add(socket);
    socket.once('close', () => open.delete(socket));
  });
  return pool;
}

/** mysql2 waits for a free connection without limit, so this puts one. */
export async function acquire(pool: Pool): Promise<PoolConnection> {
  const connection = pool.getConnection();
  try {
    return await within(WAIT_MS, 'waiting for a database connection', connection);
  } catch (error) {
    // Whoever gets it later is nobody: hand it back.
    connection.then((late) => late.release()).catch(() => {});
    throw error;
  }
}

/**
 * Removes a connection that can no longer be trusted. mysql2's destroy only ends its own side of the
 * socket, which a silent server never completes.
 */
export function discard(connection: PoolConnection): void {
  connection.destroy();
  socketOf((connection as unknown as { connection: unknown }).connection).destroy();
}

export async function ping(pool: Pool): Promise<void> {
  const connection = await acquire(pool);
  try {
    await connection.query({ sql: 'SELECT 1', timeout: WAIT_MS });
    connection.release();
  } catch (error) {
    discard(connection);
    throw error;
  }
}

/** Says goodbye to the server if it answers in time, and closes every socket either way. */
export async function closePool(pool: Pool): Promise<void> {
  // Not getting an answer is one of the cases this handles, so it is not an error.
  await within(WAIT_MS, 'closing the pool', pool.end()).catch(() => {});
  for (const socket of sockets.get(pool) ?? []) socket.destroy();
}
