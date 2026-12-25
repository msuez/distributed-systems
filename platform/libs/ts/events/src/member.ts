import { errorFields } from '@ds/messaging/shared';
import { Consumer, type Message } from '@platformatic/kafka';
import { createLanes } from './lanes.ts';
import { createOwnership } from './ownership.ts';
import { pause } from './pause.ts';
import type { Logger } from './types.ts';

export interface MemberOptions {
  brokers: string[];
  group: string;
  topics: string[];
  logger: Logger;
  sessionTimeoutMs: number;
  heartbeatIntervalMs: number;
  /**
   * Records read ahead of the handlers, so that a waiting partition does not stop the others until
   * this many are queued. The limit is shared by all partitions.
   */
  readAhead: number;
  deliver: (record: Message, signal: AbortSignal) => Promise<boolean>;
}

/**
 * The stream may fail in the tick that creates it, before anyone who awaits it can listen, and an
 * error event without a listener ends the process. Whoever reads the stream still gets the error.
 */
const openStream = (consumer: Consumer, topics: string[]) =>
  new Promise<Awaited<ReturnType<typeof consumer.consume>>>((resolve, reject) => {
    const options = {
      topics,
      mode: 'committed',
      fallbackMode: 'earliest',
      autocommit: false,
      recoverFetchErrors: true,
    } as const;
    consumer.consume(options, (error, stream) => {
      if (!stream) return reject(error);
      stream.on('error', () => {});
      resolve(stream);
    });
  });

/** One membership of the group: reads its partitions and commits what was delivered. */
export function joinGroup(options: MemberOptions) {
  const { group, logger } = options;
  const consumer = new Consumer({
    clientId: group,
    groupId: group,
    bootstrapBrokers: options.brokers,
    sessionTimeout: options.sessionTimeoutMs,
    heartbeatInterval: options.heartbeatIntervalMs,
    rebalanceTimeout: options.sessionTimeoutMs * 2,
    // A membership lost to an outage is taken up again, not left for dead.
    groupLostRejoinDelay: 1000,
  });
  const ownership = createOwnership();

  async function commit(record: Message, signal: AbortSignal) {
    const { topic, partition, offset, leaderEpoch } = record;
    // Kafka accepts a commit for a partition that moved on: that would undo its new owner's.
    while (ownership.holds(topic, partition)) {
      try {
        const offsets = [{ topic, partition, offset: offset + 1n, leaderEpoch }];
        return await consumer.commit({ offsets });
      } catch (error) {
        logger.warn({ topic, partition, ...errorFields(error) }, 'offset not committed');
        if (!(await pause(1000, signal))) return;
      }
    }
  }

  const lanes = createLanes(async (record, signal) => {
    if (await options.deliver(record, signal)) await commit(record, signal);
  });
  const stopping = new AbortController();
  consumer.on('error', (error) => logger.warn(errorFields(error), 'kafka consumer error'));
  // The client rides out an outage without a word, so this is how one shows in the logs.
  consumer.on('consumer:heartbeat:error', ({ error }) =>
    logger.warn(errorFields(error), 'kafka heartbeat failed'),
  );
  consumer.on('consumer:group:join', () => {
    ownership.update(consumer.assignments ?? [], consumer.generationId);
    lanes.keep(ownership.holds);
  });
  let close: () => Promise<unknown> = async () => {};

  return {
    /** Resolves when `stop` was called, and rejects when the stream fails. */
    async run() {
      const stream = await openStream(consumer, options.topics);
      close = () => stream.close();
      if (stopping.signal.aborted) return stream.close();
      for await (const record of stream) {
        const { topic, partition, metadata } = record;
        const { generationId: generation } = metadata.consumer as { generationId: number };
        if (!stopping.signal.aborted && ownership.accepts({ topic, partition, generation })) {
          lanes.add(record);
        }
        while (lanes.queued() >= options.readAhead && (await pause(100, stopping.signal)));
      }
    },
    /** Finishes what is running and commits it, then leaves the group. */
    async stop() {
      stopping.abort();
      await close().catch(() => {});
      await lanes.stop();
      await consumer.close(true);
    },
    /** Leaves without waiting for anything. */
    abandon: () => consumer.close(true),
  };
}
