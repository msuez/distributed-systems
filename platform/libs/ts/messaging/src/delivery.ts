import { setTimeout as sleep } from 'node:timers/promises';
import { fromBinary } from '@bufbuild/protobuf';
import { type CommandKey, commandSchema } from '@ds/rpc';
import { context, propagation, ROOT_CONTEXT } from '@opentelemetry/api';
import { type AsyncMessage, ConsumerStatus } from 'rabbitmq-client';
import { withDeadline } from './deadline.ts';
import { errorFields } from './error-fields.ts';
import type { Publisher } from './publisher.ts';
import { isMessageId, nextStep } from './retry-policy.ts';
import type { Handler, Logger } from './types.ts';

export interface DeliveryOptions {
  service: string;
  handlers: Partial<Record<string, Handler<CommandKey>>>;
  publisher: Publisher;
  logger: Logger;
  retryDelaysMs: readonly [number, number, number];
  handlerTimeoutMs: number;
  neverDeadLetter: ReadonlySet<string>;
}

/** The work a message asks for, or undefined when no retry could ever process it. */
function jobFor(message: AsyncMessage, handlers: DeliveryOptions['handlers']) {
  const { type, messageId, rawBody } = message;
  if (!isMessageId(messageId) || !type || !Object.hasOwn(handlers, type)) return undefined;
  const handler = handlers[type];
  if (!handler) return undefined;
  try {
    const body = fromBinary(commandSchema(type as CommandKey), rawBody);
    return (signal: AbortSignal) => handler(body, { messageId, signal });
  } catch {
    return undefined;
  }
}

/** Runs the handler and answers the broker: ack once done or moved on, otherwise requeue. */
export function createDeliveryHandler(options: DeliveryOptions) {
  const { service, handlers, publisher, logger } = options;

  return async (message: AsyncMessage): Promise<ConsumerStatus> => {
    const { type, messageId, headers = {}, rawBody } = message;
    const previous: unknown = headers['x-attempt'];
    const job = jobFor(message, handlers);
    let failure: object = { errorName: 'NotProcessable' };
    if (job) {
      const trace = propagation.extract(ROOT_CONTEXT, headers);
      try {
        await withDeadline(options.handlerTimeoutMs, 'handler', (signal) =>
          context.with(trace, job, undefined, signal),
        );
        return ConsumerStatus.ACK;
      } catch (error) {
        failure = errorFields(error);
      }
    }

    const step = job
      ? nextStep(
          previous,
          options.retryDelaysMs,
          Math.random,
          options.neverDeadLetter.has(type ?? ''),
        )
      : { suffix: '.dead', attempt: typeof previous === 'string' ? previous : undefined };
    const fields = { type, messageId, attempt: Number(step.attempt ?? 0), ...failure };
    const copied = {
      ...(typeof headers.traceparent === 'string' && { traceparent: headers.traceparent }),
      ...(step.attempt && { 'x-attempt': step.attempt }),
    };
    try {
      const expiration = 'expiration' in step ? step.expiration : undefined;
      const outgoing = { messageId, type, headers: copied, expiration };
      await publisher.send(service, step.suffix, outgoing, rawBody);
    } catch (error) {
      logger.error({ ...fields, ...errorFields(error) }, 'command not moved, requeued');
      await sleep(1000);
      return ConsumerStatus.NACK;
    }
    const outcome = step.suffix === '.dead' ? 'command moved to the dead queue' : 'command retried';
    logger.warn(fields, outcome);
    return ConsumerStatus.ACK;
  };
}
