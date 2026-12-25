import { fromBinary } from '@bufbuild/protobuf';
import { isMessageId } from '@ds/messaging/shared';
import { type Context, propagation, ROOT_CONTEXT } from '@opentelemetry/api';
import type { Message } from '@platformatic/kafka';
import { EVENTS, type EventTopic } from './registry.ts';
import type { Handler, Handlers } from './types.ts';

const header = (record: Message, name: string) => {
  for (const [key, value] of record.headers) if (String(key) === name) return String(value);
  return undefined;
};

/** The record's message id, only if it is one: anything else in that header is not ours to log. */
export function messageIdOf(record: Message): string | undefined {
  const id = header(record, 'message-id');
  return isMessageId(id) ? id : undefined;
}

export interface Job {
  /** The context of whoever published the record. */
  parent: Context;
  run: (signal: AbortSignal) => Promise<void>;
}

/** The work a record asks for, or undefined when no retry could ever process it. */
export function jobFor(record: Message, event: EventTopic, handlers: Handlers): Job | undefined {
  const messageId = messageIdOf(record);
  const handler = handlers[event] as Handler<EventTopic> | undefined;
  if (!messageId || !handler || !record.value) return undefined;
  const traceparent = header(record, 'traceparent');
  const parent = propagation.extract(ROOT_CONTEXT, traceparent ? { traceparent } : {});
  try {
    const body = fromBinary(EVENTS[event], record.value);
    return { parent, run: (signal) => handler(body, { messageId, signal }) };
  } catch {
    return undefined;
  }
}
