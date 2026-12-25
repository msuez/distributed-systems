// Producer and consumer spans and the ds.* message metrics, shared by both brokers.

import { instruments, SECONDS } from '@ds/telemetry/instruments';
import { type Context, context, SpanKind, SpanStatusCode, trace } from '@opentelemetry/api';
import { errorFields } from './error-fields.ts';

interface Message {
  system: 'rabbitmq' | 'kafka';
  /** A command key or a topic, never anything a message carries. */
  destination: string;
  messageId?: string | undefined;
}

const made = instruments('@ds/messaging', (meter) => ({
  processed: meter.createCounter('ds.messages.processed', { unit: '{message}' }),
  duration: meter.createHistogram('ds.message.duration', SECONDS),
}));

const attributesOf = ({ system, destination, messageId }: Message, type: 'send' | 'process') => ({
  'messaging.system': system,
  'messaging.destination.name': destination,
  'messaging.operation.type': type,
  ...(messageId && { 'messaging.message.id': messageId }),
});

/** Runs `work` in a span. A failure is told by its code or class: messages can carry names. */
function inSpan<T>(
  name: string,
  options: { kind: SpanKind; attributes: Record<string, string | number> },
  parent: Context,
  work: () => Promise<T>,
) {
  const span = trace.getTracer('@ds/messaging').startSpan(name, options, parent);
  return context.with(trace.setSpan(parent, span), async () => {
    try {
      return await work();
    } catch (error) {
      const { errorName, errorCode } = errorFields(error);
      span.setAttribute('error.type', errorCode ?? errorName);
      span.setStatus({ code: SpanStatusCode.ERROR });
      throw error;
    } finally {
      span.end();
    }
  });
}

export const tracePublish = <T>(message: Message, send: () => Promise<T>) => {
  const options = { kind: SpanKind.PRODUCER, attributes: attributesOf(message, 'send') };
  return inSpan(`publish ${message.destination}`, options, context.active(), send);
};

/** One attempt at a message, as a child of whoever published it. */
export async function traceProcess<T>(
  message: Message & { attempt: number; parent: Context },
  handle: () => Promise<T>,
) {
  const attributes = { ...attributesOf(message, 'process'), 'ds.attempt': message.attempt };
  const options = { kind: SpanKind.CONSUMER, attributes };
  const started = performance.now();
  try {
    return await inSpan(`process ${message.destination}`, options, message.parent, handle);
  } finally {
    const seconds = (performance.now() - started) / 1000;
    made().duration.record(seconds, { key: message.destination });
  }
}

export const recordProcessed = (key: string, outcome: 'ok' | 'retry' | 'dead') =>
  made().processed.add(1, { key, outcome });
