import { setImmediate as nextTurn } from 'node:timers/promises';
import type { Connection } from 'rabbitmq-client';
import { withDeadline } from './deadline.ts';
import { declareQueues, workQueue } from './topology.ts';

const CONFIRM_MS = 3000;

export interface Outgoing {
  messageId?: string | undefined;
  type?: string | undefined;
  headers: Record<string, string>;
  expiration?: string | undefined;
}

export function createPublisher(connection: Connection) {
  const channel = connection.createPublisher({ confirm: true });
  const declared = new Map<string, Promise<void>>();
  const inFlight = new Set<{ queue: string; messageId?: string | undefined; returned: boolean }>();

  // A reconnection may be to a broker that lost its queues. The first connection is not one: what
  // is being declared while it opens is still valid.
  let connections = 0;
  connection.on('connection', () => {
    if (connections++ > 0) declared.clear();
  });
  channel.on('basic.return', (message: { routingKey: string; messageId?: string }) => {
    for (const sent of inFlight) {
      if (sent.queue === message.routingKey && sent.messageId === message.messageId) {
        sent.returned = true;
      }
    }
  });

  function declare(service: string): Promise<void> {
    let pending = declared.get(service);
    if (!pending) {
      pending = declareQueues(connection, service);
      declared.set(service, pending);
      pending.catch(() => declared.delete(service));
    }
    return pending;
  }

  /** Resolves once the broker confirmed the message in `<service>.commands<suffix>`. */
  async function send(service: string, suffix: string, message: Outgoing, body: Buffer) {
    const queue = `${workQueue(service)}${suffix}`;
    const sent = { queue, messageId: message.messageId, returned: false };
    inFlight.add(sent);
    try {
      await withDeadline(CONFIRM_MS, `publish to ${queue}`, async (signal) => {
        await declare(service);
        signal.throwIfAborted();
        const { messageId, type, headers, expiration } = message;
        await channel.send(
          {
            routingKey: queue,
            mandatory: true,
            durable: true,
            contentType: 'application/protobuf',
            headers,
            ...(messageId && { messageId }),
            ...(type && { type }),
            ...(expiration && { expiration }),
          },
          body,
        );
        // The return of an unroutable message precedes its confirm, but is emitted a turn later.
        await nextTurn();
      });
      if (sent.returned) {
        declared.delete(service);
        throw new Error(`message returned: no queue ${queue}`);
      }
    } finally {
      inFlight.delete(sent);
    }
  }

  /** Declares again even if this process already did. */
  const redeclare = (service: string) => {
    declared.delete(service);
    return declare(service);
  };

  return { send, redeclare, close: () => channel.close() };
}

export type Publisher = ReturnType<typeof createPublisher>;
