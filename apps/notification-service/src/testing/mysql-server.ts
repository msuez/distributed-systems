import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { type AddressInfo, createServer } from 'node:net';
import { setTimeout as sleep } from 'node:timers/promises';

const docker = (...args: string[]) => execFileSync('docker', args, { stdio: 'pipe' }).toString();

async function freePort() {
  const server = createServer();
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  const { port } = server.address() as AddressInfo;
  await new Promise((resolve) => server.close(resolve));
  return port;
}

/** A MySQL of the test's own, to restart and to make forget passwords without touching others. */
export async function ownMysql() {
  const name = `notification-test-mysql-${randomUUID().slice(0, 8)}`;
  const port = await freePort();
  // No tmpfs: the accounts must survive the restart.
  docker(
    ...['run', '--detach', '--rm', '--name', name, '--publish', `127.0.0.1:${port}:3306`],
    ...['--env', 'MYSQL_ROOT_PASSWORD=local-only', '--env', 'MYSQL_DATABASE=notification'],
    ...['--env', 'MYSQL_USER=notification', '--env', 'MYSQL_PASSWORD=local-only', 'mysql:8.4'],
  );
  const root = (sql: string) =>
    docker(
      'exec',
      '--env',
      'MYSQL_PWD=local-only',
      name,
      'mysql',
      '-h127.0.0.1',
      '-uroot',
      '-e',
      sql,
    );
  /** Asks as root, so that the application user's password is never cached by the wait. */
  const ready = async () => {
    for (let tries = 0; tries < 120; tries++) {
      try {
        return root('SELECT 1');
      } catch {
        await sleep(500);
      }
    }
    throw new Error('MySQL did not start');
  };
  await ready();

  return {
    url: `mysql://notification:local-only@127.0.0.1:${port}/notification`,
    /** What a restart does to the password cache of caching_sha2_password. */
    forgetPasswords: () => root('FLUSH PRIVILEGES'),
    killConnections: () => {
      const sql = "SELECT id FROM information_schema.processlist WHERE user = 'notification'";
      const ids = root(sql).split('\n').slice(1).filter(Boolean);
      if (ids.length === 0) throw new Error('the pool had no connection to kill');
      root(ids.map((id) => `KILL ${id}`).join(';'));
    },
    restart: async () => {
      docker('restart', name);
      await ready();
    },
    remove: () => docker('rm', '--force', '--volumes', name),
  };
}
