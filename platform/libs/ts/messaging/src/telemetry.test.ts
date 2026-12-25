import { startSession } from '@ds/telemetry/testing/session.ts';
import { ConsumerStatus } from 'rabbitmq-client';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { createDeliveryHandler, type DeliveryOptions } from './delivery.ts';

const messageId = '0199a1b2-0000-7000-8000-0000000000aa';
const traceId = '4bf92f3577b34da6a3ce929d0e0e4736';
const traceparent = `00-${traceId}-00f067aa0ba902b7-01`;
const key = 'notification:delete-contact';

let session: Awaited<ReturnType<typeof startSession>>;
beforeEach(async () => {
  session = await startSession();
});
afterEach(() => session.close());

const handler = (run: () => Promise<void>, send = async () => {}) =>
  createDeliveryHandler({
    service: 'notification',
    handlers: { [key]: run },
    publisher: { send } as unknown as DeliveryOptions['publisher'],
    logger: { info: () => {}, warn: () => {}, error: () => {} },
    retryDelaysMs: [1, 2, 3],
    handlerTimeoutMs: 1000,
    neverDeadLetter: new Set(),
  });

const message = (headers: Record<string, string>, type = key) =>
  ({ type, messageId, headers, rawBody: Buffer.alloc(0) }) as never;

const outcomes = () =>
  session
    .metrics()
    .filter((point) => point.name === 'ds.messages.processed')
    .map(({ attributes, value }) => ({ ...attributes, value }));

describe('command consumer telemetry', () => {
  it('continues the sender trace in a consumer span', async () => {
    expect(await handler(async () => {})(message({ traceparent }))).toBe(ConsumerStatus.ACK);
    await session.flush();
    expect(session.spans()).toEqual([
      expect.objectContaining({
        name: `process ${key}`,
        kind: 5,
        traceId,
        parentSpanId: '00f067aa0ba902b7',
        status: 0,
        attributes: {
          'messaging.system': 'rabbitmq',
          'messaging.destination.name': key,
          'messaging.operation.type': 'process',
          'messaging.message.id': messageId,
          'ds.attempt': 0,
        },
      }),
    ]);
    expect(outcomes()).toEqual([{ key, outcome: 'ok', value: 1 }]);
    expect(session.metrics()).toContainEqual(
      expect.objectContaining({ name: 'ds.message.duration', unit: 's', attributes: { key } }),
    );
  });

  it('marks failures with the error class only, and counts retries and dead ones', async () => {
    const failing = handler(async () => {
      throw new TypeError('no contact for ada@example.com');
    });
    await failing(message({ traceparent }));
    await failing(message({ traceparent, 'x-attempt': '3' }));
    await failing(message({}, 'secret@example.com' as typeof key));
    await session.flush();

    expect(session.spans().map((s) => [s.name, s.status, s.attributes['error.type']])).toEqual([
      [`process ${key}`, 2, 'TypeError'],
      [`process ${key}`, 2, 'TypeError'],
      ['process unknown', 2, 'NotProcessable'],
    ]);
    expect(session.spans()[1]?.attributes['ds.attempt']).toBe(3);
    expect(outcomes()).toEqual(
      expect.arrayContaining([
        { key, outcome: 'retry', value: 1 },
        { key, outcome: 'dead', value: 1 },
        { key: 'unknown', outcome: 'dead', value: 1 },
      ]),
    );
    expect(session.text()).not.toContain('example.com');
  });
});
