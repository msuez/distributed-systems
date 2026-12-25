import { errorFields, recordProcessed, traceProcess, withDeadline } from '@ds/messaging/shared';
import type { Message } from '@platformatic/kafka';
import { pause } from './pause.ts';
import { type Job, messageIdOf } from './record.ts';
import { retryDelay, type Schedule } from './schedule.ts';
import type { Logger } from './types.ts';

export interface Delivering {
  schedule: Schedule;
  handlerTimeoutMs: number;
  logger: Logger;
  jobFor: (record: Message) => Job | undefined;
  deadLetter: (record: Message) => Promise<void>;
}

/**
 * Sees a record through: handled, after retries in place if need be, or copied to the dead topic.
 * True when its offset may be committed; false when the signal stopped a wait, so it stays.
 */
export async function deliver(record: Message, options: Delivering, signal: AbortSignal) {
  const { schedule, logger } = options;
  const fields = {
    topic: record.topic,
    partition: record.partition,
    offset: String(record.offset),
    messageId: messageIdOf(record),
  };
  let attempt = 0;
  const job = options.jobFor(record);
  const started = performance.now();
  while (job) {
    attempt++;
    const delivery = {
      system: 'kafka' as const,
      destination: record.topic,
      messageId: fields.messageId,
      // How many attempts came before, as the Go services count.
      attempt: attempt - 1,
      parent: job.parent,
    };
    try {
      await traceProcess(delivery, () =>
        withDeadline(options.handlerTimeoutMs, 'handler', job.run),
      );
      recordProcessed(record.topic, 'ok');
      return true;
    } catch (error) {
      const wait = retryDelay(schedule, attempt - 1, performance.now() - started);
      if (wait === undefined) {
        logger.error({ ...fields, attempt, ...errorFields(error) }, 'event given up');
        break;
      }
      recordProcessed(record.topic, 'retry');
      logger.warn({ ...fields, attempt, ...errorFields(error) }, 'event not handled, will retry');
      if (!(await pause(wait, signal))) return false;
    }
  }
  // Never skipped: the offset stays until the dead topic has the record.
  for (;;) {
    if (signal.aborted) return false;
    try {
      await options.deadLetter(record);
      recordProcessed(record.topic, 'dead');
      logger.warn({ ...fields, attempt }, 'event moved to the dead topic');
      return true;
    } catch (error) {
      logger.error(
        { ...fields, attempt, ...errorFields(error) },
        'event not moved to the dead topic',
      );
      if (!(await pause(schedule.retryDelaysMs[0] ?? 1000, signal))) return false;
    }
  }
}
