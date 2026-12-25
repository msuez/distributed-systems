import { randomUUID, randomUUIDv7 } from 'node:crypto';
import { create, toBinary } from '@bufbuild/protobuf';
import { UserRegisteredSchema } from '@ds/contracts/identity/v1/user_registered_pb.js';
import { Admin, Consumer, Producer } from '@platformatic/kafka';
import { expect, vi } from 'vitest';
import { PARTITIONS } from '../registry.ts';

export const brokers = (process.env.KAFKA_BROKERS ?? '127.0.0.1:59092').split(',');

export interface Sent {
  key?: string;
  value?: Buffer | undefined;
  headers?: Record<string, string>;
  partition?: number;
}

export interface Received {
  key: string;
  value: Buffer;
  headers: Record<string, string>;
  partition: number;
  offset: bigint;
}

/** A UserRegistered record as auth-service writes it. */
export function userRegistered(
  userId: string = randomUUIDv7(),
  messageId: string = randomUUIDv7(),
) {
  const value = Buffer.from(
    toBinary(UserRegisteredSchema, create(UserRegisteredSchema, { userId })),
  );
  return { key: userId, value, headers: { 'message-id': messageId } };
}

const toMessage = (topic: string, { key, value, headers = {}, partition }: Sent) => ({
  topic,
  ...(key !== undefined && { key: Buffer.from(key) }),
  ...(value && { value }),
  ...(partition !== undefined && { partition }),
  headers: new Map(Object.entries(headers).map(([k, v]) => [Buffer.from(k), Buffer.from(v)])),
});

/** One per test: a topic and a group of its own, deleted afterwards. */
export function testTopic(servers: string[] = brokers) {
  const run = randomUUID().slice(0, 8);
  const topic = `test.events.${run}`;
  const group = `test-group-${run}`;
  const dead = `${topic}.${group}.dead`;
  const options = { clientId: `test-${run}`, bootstrapBrokers: servers };
  const readers: (() => Promise<unknown>)[] = [];

  const admin = async <T>(work: (client: Admin) => Promise<T>) => {
    const client = new Admin(options);
    try {
      return await work(client);
    } finally {
      await client.close();
    }
  };
  const createTopic = (name = topic) =>
    admin((client) => client.createTopics({ topics: [name], partitions: PARTITIONS, replicas: 1 }));

  const deleteTopic = (name: string) => admin((client) => client.deleteTopics({ topics: [name] }));

  /** One request for each group of records, in order. */
  const sendAll = async (groups: Sent[][], name: string) => {
    const producer = new Producer(options);
    try {
      for (const records of groups) {
        await producer.send({ messages: records.map((record) => toMessage(name, record)) });
      }
    } finally {
      await producer.close();
    }
  };
  const send = (records: Sent[], name = topic) =>
    sendAll(
      records.map((record) => [record]),
      name,
    );
  const sendBatch = (records: Sent[]) => sendAll([records], topic);

  /** Everything the topic holds and receives from now on. */
  const read = async (name = dead) => {
    const consumer = new Consumer({ ...options, groupId: `reader-${randomUUID()}` });
    const stream = await consumer.consume({ topics: [name], mode: 'earliest', autocommit: false });
    const records: Received[] = [];
    stream.on('data', (message) => {
      records.push({
        key: String(message.key),
        value: message.value,
        headers: Object.fromEntries([...message.headers].map(([k, v]) => [String(k), String(v)])),
        partition: message.partition,
        offset: message.offset,
      });
    });
    readers.push(async () => {
      await stream.close();
      await consumer.close(true);
    });
    return records;
  };

  /** The group's committed offset in each partition; -1 where there is none. */
  const committed = async (name = topic) => {
    const consumer = new Consumer({ ...options, groupId: group });
    try {
      const partitions = Array.from({ length: PARTITIONS }, (_, index) => index);
      const offsets = await consumer.listCommittedOffsets({
        topics: [{ topic: name, partitions }],
      });
      return (offsets.get(name) ?? []).map(Number);
    } finally {
      await consumer.close();
    }
  };
  const waitCommitted = (expected: number[]) =>
    vi.waitFor(async () => expect(await committed()).toEqual(expected), { timeout: 15_000 });

  /** Forgets the group's offsets, as a replay from the start does. */
  const deleteGroup = () => admin((client) => client.deleteGroups({ groups: [group] }));

  const cleanUp = async () => {
    for (const close of readers) await close().catch(() => {});
    await admin(async (client) => {
      await client.deleteGroups({ groups: [group] }).catch(() => {});
      for (const name of [topic, dead]) {
        await client.deleteTopics({ topics: [name] }).catch(() => {});
      }
    });
  };

  return {
    topic,
    group,
    dead,
    createTopic,
    deleteTopic,
    deleteGroup,
    send,
    sendBatch,
    read,
    committed,
    waitCommitted,
    cleanUp,
  };
}
