import { execFileSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { type AddressInfo, createServer } from 'node:net';
import { Admin } from '@platformatic/kafka';
import { vi } from 'vitest';

const docker = (...args: string[]) => execFileSync('docker', args, { stdio: 'pipe' });

async function freePort() {
  const server = createServer();
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  const { port } = server.address() as AddressInfo;
  await new Promise((resolve) => server.close(resolve));
  return port;
}

const settings = (port: number) => ({
  KAFKA_NODE_ID: '1',
  KAFKA_PROCESS_ROLES: 'broker,controller',
  KAFKA_LISTENERS: 'PLAINTEXT://:9092,CONTROLLER://:9093',
  KAFKA_ADVERTISED_LISTENERS: `PLAINTEXT://127.0.0.1:${port}`,
  KAFKA_CONTROLLER_LISTENER_NAMES: 'CONTROLLER',
  KAFKA_LISTENER_SECURITY_PROTOCOL_MAP: 'CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT',
  KAFKA_CONTROLLER_QUORUM_VOTERS: '1@localhost:9093',
  KAFKA_AUTO_CREATE_TOPICS_ENABLE: 'false',
  KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: '1',
  KAFKA_OFFSETS_TOPIC_NUM_PARTITIONS: '3',
  KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS: '0',
});

/** A broker of the test's own, to be late, stop and come back without touching others. */
export async function ownKafka() {
  const name = `events-test-kafka-${randomUUID().slice(0, 8)}`;
  const port = await freePort();
  const servers = [`127.0.0.1:${port}`];
  const env = Object.entries(settings(port)).flatMap(([key, value]) => [
    '--env',
    `${key}=${value}`,
  ]);
  docker(
    ...['create', '--name', name, '--publish', `127.0.0.1:${port}:9092`, ...env],
    'apache/kafka-native:4.4.0',
  );
  const ready = () =>
    vi.waitFor(
      async () => {
        const admin = new Admin({ clientId: name, bootstrapBrokers: servers, retries: 0 });
        try {
          await admin.listTopics();
        } finally {
          await admin.close();
        }
      },
      { timeout: 30_000, interval: 250 },
    );
  return {
    servers,
    start: async () => {
      docker('start', name);
      await ready();
    },
    stop: () => docker('stop', '--time', '1', name),
    remove: () => docker('rm', '--force', '--volumes', name),
  };
}
