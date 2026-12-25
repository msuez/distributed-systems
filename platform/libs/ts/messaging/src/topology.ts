import type { Connection } from 'rabbitmq-client';

/** The work queue of a service. Its other queues add a suffix to this name. */
export const workQueue = (service: string) => `${service}.commands`;

const quorum = { 'x-queue-type': 'quorum' } as const;
/** Limits how long a command nobody could process keeps the personal data it carries. */
const DEAD_TTL_MS = 7 * 24 * 60 * 60 * 1000;
const deadLettersTo = (queue: string) => ({
  ...quorum,
  'x-dead-letter-exchange': '',
  'x-dead-letter-routing-key': queue,
  'x-dead-letter-strategy': 'at-least-once',
  'x-overflow': 'reject-publish' as const,
});

export const workQueueOptions = (service: string) => ({
  queue: workQueue(service),
  durable: true,
  arguments: deadLettersTo(`${workQueue(service)}.dead`),
});

/** Declares the service's five queues, with exactly the arguments of the wire protocol. */
export async function declareQueues(connection: Connection, service: string): Promise<void> {
  const work = workQueue(service);
  const dead = { ...quorum, 'x-message-ttl': DEAD_TTL_MS };
  await connection.queueDeclare({ queue: `${work}.dead`, durable: true, arguments: dead });
  await connection.queueDeclare(workQueueOptions(service));
  for (const delay of ['1s', '5s', '30s']) {
    const queue = `${work}.retry.${delay}`;
    await connection.queueDeclare({ queue, durable: true, arguments: deadLettersTo(work) });
  }
}
