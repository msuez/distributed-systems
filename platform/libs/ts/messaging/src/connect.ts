import { randomUUIDv7 } from 'node:crypto';
import { create, toBinary } from '@bufbuild/protobuf';
import { commandSchema, commandTargetOf } from '@ds/rpc';
import { context, propagation } from '@opentelemetry/api';
import { Connection, type Consumer } from 'rabbitmq-client';
import { startConsumer } from './consumer.ts';
import { withDeadline } from './deadline.ts';
import type { DeliveryOptions } from './delivery.ts';
import { errorFields } from './error-fields.ts';
import { createPublisher } from './publisher.ts';
import { tracePublish } from './telemetry.ts';
import type { Messaging, MessagingOptions } from './types.ts';

const RETRY_DELAYS_MS = [1000, 5000, 30_000] as const;
const HANDLER_TIMEOUT_MS = 10_000;
const DRAIN_MS = 15_000;

/** Connects in the background and reconnects forever: a broker that is down is not an error here. */
export function connectMessaging({ url, logger, testing = {} }: MessagingOptions): Messaging {
  const connection = new Connection({
    url,
    acquireTimeout: 3000,
    connectionTimeout: 5000,
    heartbeat: 10,
    retryLow: 200,
    retryHigh: 10_000,
  });
  connection.on('error', (error) => logger.warn(errorFields(error), 'rabbitmq connection lost'));
  connection.on('connection', () => logger.info({}, 'rabbitmq connected'));
  const publisher = createPublisher(connection);
  const consumers: Consumer[] = [];
  const nameOf = testing.serviceName ?? ((service: string) => service);

  async function drain() {
    try {
      const stopped = Promise.all(consumers.map((consumer) => consumer.close()));
      await withDeadline(DRAIN_MS, 'drain', () => stopped);
      await publisher.close();
      await withDeadline(DRAIN_MS, 'disconnect', () => connection.close());
    } catch (error) {
      logger.warn(errorFields(error), 'rabbitmq closed before finishing');
      connection.unsafeDestroy();
    }
  }
  let closing: Promise<void> | undefined;

  return {
    async rpcAsyncRequest(key, body, { messageId = randomUUIDv7() } = {}) {
      await tracePublish({ system: 'rabbitmq', destination: key, messageId }, async () => {
        const schema = commandSchema(key);
        const carrier: Record<string, string> = {};
        propagation.inject(context.active(), carrier);
        // The wire protocol has no other trace header, whatever the registered propagator writes.
        const { traceparent } = carrier;
        const headers: Record<string, string> = traceparent ? { traceparent } : {};
        const bytes = Buffer.from(toBinary(schema, create(schema, body)));
        const service = nameOf(commandTargetOf(key));
        await publisher.send(service, '', { messageId, type: key, headers }, bytes);
      });
    },
    consume(service, handlers, { neverDeadLetter = [] } = {}) {
      const options = {
        service: nameOf(service),
        handlers: handlers as unknown as DeliveryOptions['handlers'],
        publisher,
        logger,
        retryDelaysMs: testing.retryDelaysMs ?? RETRY_DELAYS_MS,
        handlerTimeoutMs: testing.handlerTimeoutMs ?? HANDLER_TIMEOUT_MS,
        neverDeadLetter: new Set<string>(neverDeadLetter),
      };
      consumers.push(startConsumer(connection, options));
    },
    close() {
      closing ??= drain();
      return closing;
    },
  };
}
