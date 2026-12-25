import { create, toBinary } from '@bufbuild/protobuf';
import { UserRegisteredSchema } from '@ds/contracts/identity/v1/user_registered_pb.js';
import { startSession } from '@ds/telemetry/testing/session.ts';
import { afterEach, beforeEach, expect, it } from 'vitest';
import { deliver } from './deliver.ts';
import { jobFor } from './record.ts';
import type { Handlers } from './types.ts';

const topic = 'identity.user.registered.v1';
const messageId = '0199a1b2-0000-7000-8000-0000000000aa';
const traceId = '4bf92f3577b34da6a3ce929d0e0e4736';

let session: Awaited<ReturnType<typeof startSession>>;
beforeEach(async () => {
  session = await startSession();
});
afterEach(() => session.close());

const record = (value: Buffer) =>
  ({
    topic,
    partition: 0,
    offset: 1n,
    value,
    headers: new Map([
      ['message-id', messageId],
      ['traceparent', `00-${traceId}-00f067aa0ba902b7-01`],
    ]),
  }) as never;

const delivering = (handlers: Handlers) => ({
  schedule: { retryDelaysMs: [1], giveUpAfterMs: 10_000 },
  handlerTimeoutMs: 1000,
  logger: { info: () => {}, warn: () => {}, error: () => {} },
  jobFor: (incoming: Parameters<typeof jobFor>[0]) => jobFor(incoming, topic, handlers),
  deadLetter: async () => {},
});

const good = Buffer.from(toBinary(UserRegisteredSchema, create(UserRegisteredSchema, {})));

it('has one consumer span per attempt, each child of the producer', async () => {
  let attempts = 0;
  const handlers: Handlers = {
    [topic]: async () => {
      if (++attempts === 1) throw new RangeError('ada@example.com is taken');
    },
  };
  await deliver(record(good), delivering(handlers), new AbortController().signal);
  await deliver(
    record(Buffer.from('ff', 'hex')),
    delivering(handlers),
    new AbortController().signal,
  );
  await session.flush();

  const attributes = {
    'messaging.system': 'kafka',
    'messaging.destination.name': topic,
    'messaging.operation.type': 'process',
    'messaging.message.id': messageId,
  };
  const span = { name: `process ${topic}`, kind: 5, traceId, parentSpanId: '00f067aa0ba902b7' };
  expect(session.spans()).toEqual([
    expect.objectContaining({
      ...span,
      status: 2,
      attributes: { ...attributes, 'ds.attempt': 0, 'error.type': 'RangeError' },
    }),
    expect.objectContaining({ ...span, status: 0, attributes: { ...attributes, 'ds.attempt': 1 } }),
  ]);
  const outcomes = session
    .metrics()
    .filter((point) => point.name === 'ds.messages.processed')
    .map((point) => [point.attributes.outcome, point.value]);
  expect(outcomes.sort()).toEqual([
    ['dead', 1],
    ['ok', 1],
    ['retry', 1],
  ]);
  expect(session.text()).not.toContain('example.com');
});
