import { consume } from '../consume.ts';
import type { ConsumeOptions, Consumption, Handler, Handlers } from '../types.ts';
import { brokers, testTopic } from './kafka.ts';
import { recordingLogger } from './logger.ts';

export const FAST = {
  retryDelaysMs: [50, 100, 200],
  giveUpAfterMs: 500,
  sessionTimeoutMs: 6000,
  heartbeatIntervalMs: 500,
};

/** A topic of its own and consumers of it, all gone after `close`. */
export function harness() {
  const kafka = testTopic();
  const { logger, lines } = recordingLogger();
  const running: Consumption[] = [];

  const start = (
    handler: Handler<'identity.user.registered.v1'>,
    testing: ConsumeOptions['testing'] = {},
    servers: string[] = brokers,
  ) => {
    const handlers: Handlers = { 'identity.user.registered.v1': handler };
    const consumption = consume(kafka.group, handlers, {
      brokers: servers,
      logger,
      testing: { ...FAST, topicName: () => kafka.topic, ...testing },
    });
    running.push(consumption);
    return consumption;
  };
  const close = async () => {
    for (const consumption of running) await consumption.close();
    await kafka.cleanUp();
  };
  return { ...kafka, lines, start, close };
}
