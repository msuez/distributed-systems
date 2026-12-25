import { randomUUID } from 'node:crypto';
import { Connection } from 'rabbitmq-client';
import { connectMessaging } from '../index.ts';
import type { Logger, MessagingOptions } from '../types.ts';
import { proxyTo } from './proxy.ts';

export const url = process.env.AMQP_URL ?? 'amqp://ds:local-only@127.0.0.1:56672';
export const DELAYS = [100, 200, 300] as const;
const suffixes = ['', '.retry.1s', '.retry.5s', '.retry.30s', '.dead'];

export function recordingLogger() {
  const lines: string[] = [];
  const write = (fields: object, message: string) => {
    lines.push(JSON.stringify({ ...fields, message }));
  };
  const logger: Logger = { info: write, warn: write, error: write };
  return { logger, lines };
}

/** One per test: queues of its own, a raw connection to inspect them, and full cleanup. */
export async function testBroker() {
  const run = randomUUID().slice(0, 8);
  const name = (service: string) => `${service}-test-${run}`;
  const raw = new Connection(url);
  const closers: (() => Promise<unknown>)[] = [];
  const { logger, lines } = recordingLogger();

  const connect = (options: { url?: string; testing?: MessagingOptions['testing'] } = {}) => {
    const messaging = connectMessaging({
      url: options.url ?? url,
      logger,
      testing: { retryDelaysMs: DELAYS, serviceName: name, ...options.testing },
    });
    closers.push(() => messaging.close());
    return messaging;
  };
  const proxy = async () => {
    const tunnel = await proxyTo(url);
    closers.push(tunnel.close);
    return tunnel;
  };
  const queue = (service: string, suffix = '') => `${name(service)}.commands${suffix}`;
  const get = (queueName: string) => raw.basicGet({ queue: queueName, noAck: true });
  const count = async (queueName: string) =>
    (await raw.queueDeclare({ queue: queueName, passive: true })).messageCount;
  const close = async () => {
    for (const closer of closers.reverse()) await closer();
    for (const service of ['auth', 'notification']) {
      for (const suffix of suffixes) await raw.queueDelete({ queue: queue(service, suffix) });
    }
    await raw.close();
  };
  return { raw, lines, connect, proxy, queue, get, count, close };
}
