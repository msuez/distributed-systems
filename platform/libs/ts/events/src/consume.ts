import { errorFields, withDeadline } from '@ds/messaging/shared';
import { createDeadLetters } from './dead-letter.ts';
import { deliver } from './deliver.ts';
import { joinGroup } from './member.ts';
import { pause } from './pause.ts';
import { jobFor } from './record.ts';
import type { EventTopic } from './registry.ts';
import { SCHEDULE } from './schedule.ts';
import { createMissingTopics } from './topics.ts';
import type { ConsumeOptions, Consumption, Handlers } from './types.ts';

const HANDLER_TIMEOUT_MS = 10_000;
const SHUTDOWN_MS = 15_000;

/**
 * Consumes the handlers' topics as `group` in the background and keeps doing so: a broker that is
 * late or away is not an error here.
 */
export function consume(group: string, handlers: Handlers, options: ConsumeOptions): Consumption {
  const { logger, testing = {} } = options;
  const brokers = [...options.brokers];
  const events = new Map(
    (Object.keys(handlers) as EventTopic[]).map((event) => [
      testing.topicName?.(event) ?? event,
      event,
    ]),
  );
  const topics = [...events.keys()];
  const deadLetters = createDeadLetters(brokers, group);
  const delivering = {
    schedule: {
      retryDelaysMs: testing.retryDelaysMs ?? SCHEDULE.retryDelaysMs,
      giveUpAfterMs: testing.giveUpAfterMs ?? SCHEDULE.giveUpAfterMs,
    },
    handlerTimeoutMs: testing.handlerTimeoutMs ?? HANDLER_TIMEOUT_MS,
    logger,
    jobFor: (record: Parameters<typeof jobFor>[0]) =>
      jobFor(record, events.get(record.topic) as EventTopic, handlers),
    deadLetter: deadLetters.send,
  };
  const stopping = new AbortController();
  let member: ReturnType<typeof joinGroup> | undefined;

  async function keepConsuming() {
    while (!stopping.signal.aborted) {
      try {
        const dead = topics.map((topic) => `${topic}.${group}.dead`);
        await createMissingTopics(brokers, group, [...topics, ...dead], stopping.signal);
        if (stopping.signal.aborted) return;
        member = joinGroup({
          brokers,
          group,
          topics,
          logger,
          sessionTimeoutMs: testing.sessionTimeoutMs ?? 30_000,
          readAhead: testing.readAhead ?? 10_000,
          heartbeatIntervalMs: testing.heartbeatIntervalMs ?? 3000,
          deliver: (record, signal) => deliver(record, delivering, signal),
        });
        await member.run();
      } catch (error) {
        if (!stopping.signal.aborted) logger.warn(errorFields(error), 'kafka unavailable');
      }
      // Closing is then up to `stop`.
      if (stopping.signal.aborted) return;
      await member?.stop().catch(() => {});
      member = undefined;
      await pause(1000, stopping.signal);
    }
  }
  const consuming = keepConsuming();

  async function stop() {
    stopping.abort();
    try {
      await withDeadline(testing.shutdownTimeoutMs ?? SHUTDOWN_MS, 'kafka shutdown', async () => {
        await member?.stop();
        await consuming;
        await deadLetters.close();
      });
    } catch (error) {
      logger.warn(errorFields(error), 'kafka closed before finishing');
      for (const closing of [member?.abandon(), deadLetters.close()]) closing?.catch(() => {});
    }
  }
  let closing: Promise<void> | undefined;

  return {
    close() {
      closing ??= stop();
      return closing;
    },
  };
}
