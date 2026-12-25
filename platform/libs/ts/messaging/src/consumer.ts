import type { Connection } from 'rabbitmq-client';
import { createDeliveryHandler, type DeliveryOptions } from './delivery.ts';
import { errorFields } from './error-fields.ts';
import { workQueueOptions } from './topology.ts';

const AT_ONCE = 10;

export function startConsumer(connection: Connection, options: DeliveryOptions) {
  const { service, publisher, logger } = options;
  const consumer = connection.createConsumer(
    {
      queue: workQueueOptions(service).queue,
      queueOptions: workQueueOptions(service),
      qos: { prefetchCount: AT_ONCE },
      concurrency: AT_ONCE,
    },
    createDeliveryHandler(options),
  );
  const report = (error: unknown) =>
    logger.warn({ service, ...errorFields(error) }, 'consumer error');
  consumer.on('error', report);
  // After every (re)subscription: the retry and dead queues must exist too.
  consumer.on('ready', () => publisher.redeclare(service).catch(report));
  return consumer;
}
