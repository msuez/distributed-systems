import type { MessageShape } from '@bufbuild/protobuf';
import type { EVENTS, EventTopic } from './registry.ts';

/** Structured logger, satisfied by pino. */
export interface Logger {
  info(fields: object, message: string): void;
  warn(fields: object, message: string): void;
  error(fields: object, message: string): void;
}

export type EventBody<T extends EventTopic> = MessageShape<(typeof EVENTS)[T]>;

export interface Delivery {
  messageId: string;
  /** Aborted when the handler ran out of time: a retry follows, so it should do nothing more. */
  signal: AbortSignal;
}

export type Handler<T extends EventTopic> = (
  event: EventBody<T>,
  delivery: Delivery,
) => Promise<void>;

export type Handlers = { [T in EventTopic]?: Handler<T> };

export interface ConsumeOptions {
  brokers: readonly string[];
  logger: Logger;
  /** Tests only: shorter waits and sessions, and topics of their own. */
  testing?: {
    /** The wait before each retry; the last one repeats. */
    retryDelaysMs?: readonly number[];
    giveUpAfterMs?: number;
    handlerTimeoutMs?: number;
    shutdownTimeoutMs?: number;
    readAhead?: number;
    sessionTimeoutMs?: number;
    heartbeatIntervalMs?: number;
    topicName?: (topic: EventTopic) => string;
  };
}

export interface Consumption {
  /** Finishes the running handlers (bounded), commits, leaves the group and disconnects. */
  close(): Promise<void>;
}
