import type { CommandBody, CommandKey, CommandMessage, CommandTarget } from '@ds/rpc';

/** Structured logger, satisfied by pino. */
export interface Logger {
  info(fields: object, message: string): void;
  warn(fields: object, message: string): void;
  error(fields: object, message: string): void;
}

export interface MessagingOptions {
  url: string;
  logger: Logger;
  /** Tests only: shorter waits, and queues of their own so test runs do not share state. */
  testing?: {
    retryDelaysMs?: readonly [number, number, number];
    handlerTimeoutMs?: number;
    serviceName?: (service: CommandTarget) => string;
  };
}

export interface Delivery {
  messageId: string;
  /** Aborted when the handler ran out of time: a retry follows, so it should do nothing more. */
  signal: AbortSignal;
}

export type Handler<K extends CommandKey> = (
  body: CommandMessage<K>,
  delivery: Delivery,
) => Promise<void>;

/** One handler per command key of the consuming service. */
export type Handlers<S extends CommandTarget> = {
  [K in Extract<CommandKey, `${S}:${string}`>]: Handler<K>;
};

export interface Messaging {
  /** Resolves once the broker confirmed the command. Does not retry. */
  rpcAsyncRequest<K extends CommandKey>(
    key: K,
    body: CommandBody<K>,
    options?: { messageId?: string | undefined },
  ): Promise<void>;
  /** Starts consuming the service's commands, and keeps doing so across reconnections. */
  consume<S extends CommandTarget>(
    service: S,
    handlers: Handlers<S>,
    options?: {
      /**
       * Commands that must not be given up, such as a compensation: after the third retry they go
       * on round the last retry queue. Those that cannot be processed still go to the dead queue.
       */
      neverDeadLetter?: readonly (keyof Handlers<S>)[];
    },
  ): void;
  /** Stops consuming, waits for running handlers (bounded), then disconnects. */
  close(): Promise<void>;
}
