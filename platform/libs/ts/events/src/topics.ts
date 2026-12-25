import { Admin } from '@platformatic/kafka';
import { PARTITIONS } from './registry.ts';

const exists = (error: unknown) =>
  Boolean(
    (error as { findBy?: (key: string, value: string) => unknown }).findBy?.(
      'apiId',
      'TOPIC_ALREADY_EXISTS',
    ),
  );

/** The broker creates no topic by itself: whoever uses one first does. */
export async function createMissingTopics(
  brokers: string[],
  clientId: string,
  topics: string[],
  signal: AbortSignal,
) {
  const admin = new Admin({ clientId, bootstrapBrokers: brokers });
  // A broker that never answers must not hold up a shutdown.
  const abandon = () => void admin.close().catch(() => {});
  signal.addEventListener('abort', abandon);
  try {
    for (const topic of topics) {
      await admin
        .createTopics({ topics: [topic], partitions: PARTITIONS, replicas: 1 })
        .catch((error) => {
          if (!exists(error)) throw error;
        });
    }
  } finally {
    signal.removeEventListener('abort', abandon);
    await admin.close();
  }
}
