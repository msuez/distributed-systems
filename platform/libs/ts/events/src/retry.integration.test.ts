import { randomUUIDv7 } from 'node:crypto';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { harness } from './testing/harness.ts';
import { userRegistered } from './testing/kafka.ts';

const wait = { timeout: 20_000 };
let test: ReturnType<typeof harness>;
afterEach(() => test.close());

describe('a record that fails', () => {
  it('is retried in place, in order, while other partitions go on', async () => {
    test = harness();
    await test.createTopic();
    const [failing, behind, other] = [randomUUIDv7(), randomUUIDv7(), randomUUIDv7()];
    await test.send([
      { ...userRegistered(failing), partition: 0 },
      { ...userRegistered(behind), partition: 0 },
    ]);
    const calls: string[] = [];
    let broken = true;
    test.start(
      async ({ userId }) => {
        calls.push(userId);
        if (userId === failing && broken) throw new Error('not yet');
      },
      { giveUpAfterMs: 60_000 },
    );
    await vi.waitFor(() => expect(calls.length).toBeGreaterThan(1), wait);
    await test.send([{ ...userRegistered(other), partition: 1 }]);
    await vi.waitFor(() => expect(calls).toContain(other), wait);
    expect(calls).not.toContain(behind);
    expect((await test.committed())[0]).toBe(-1);

    broken = false;
    await vi.waitFor(() => expect(calls.at(-1)).toBe(behind), wait);
    await test.waitCommitted([2, 1, -1]);
  });

  it('goes to the dead topic after the last retry, unchanged, and the next one is handled', async () => {
    test = harness();
    await test.createTopic();
    const dead = await (async () => {
      await test.createTopic(test.dead);
      return test.read();
    })();
    const failing = userRegistered();
    const record = { ...failing, headers: { ...failing.headers, traceparent: 'x', extra: 'kept' } };
    const next = randomUUIDv7();
    await test.send([
      { ...record, partition: 2 },
      { ...userRegistered(next), partition: 2 },
    ]);
    const calls: string[] = [];
    test.start(async ({ userId }) => {
      calls.push(userId);
      if (userId === record.key) throw new Error(`broken for alice@example.com`);
    });

    await vi.waitFor(() => expect(calls).toContain(next), wait);
    await test.waitCommitted([-1, -1, 2]);
    expect(calls.filter((id) => id === record.key).length).toBeGreaterThan(2);
    await vi.waitFor(() => expect(dead).toHaveLength(1), wait);
    expect(dead[0]).toMatchObject({ key: record.key, headers: record.headers });
    expect(dead[0]?.value).toEqual(record.value);
    const log = test.lines.join('\n');
    expect(log).toContain(record.headers['message-id']);
    expect(log).not.toContain('alice');
    expect(log).not.toContain(record.key);
  });

  it('counts a handler that does not finish in time as a failure', async () => {
    test = harness();
    await test.createTopic();
    let calls = 0;
    await test.send([{ ...userRegistered(), partition: 0 }]);
    test.start(
      async () => {
        calls++;
        if (calls === 1) await new Promise(() => {});
      },
      { handlerTimeoutMs: 200 },
    );
    await test.waitCommitted([1, -1, -1]);
    expect(calls).toBe(2);
  });

  it.each([
    ['no message-id', { headers: {} }],
    ['a message-id that is not a UUIDv7', { headers: { 'message-id': 'alice@example.com' } }],
    ['a value that does not decode', { value: Buffer.from([0xff, 0xff, 0xff]) }],
    ['no value', { value: undefined }],
  ])('goes to the dead topic at once with %s', async (_what, change) => {
    test = harness();
    await test.createTopic();
    await test.createTopic(test.dead);
    const dead = await test.read();
    const record = { ...userRegistered(), ...change, partition: 0 };
    await test.send([record]);
    let calls = 0;
    test.start(
      async () => {
        calls++;
      },
      { retryDelaysMs: [60_000], giveUpAfterMs: 600_000 },
    );

    await test.waitCommitted([1, -1, -1]);
    await vi.waitFor(() => expect(dead).toHaveLength(1), wait);
    expect(dead[0]).toMatchObject({ key: record.key, headers: record.headers });
    expect(dead[0]?.value ?? undefined).toEqual(record.value);
    expect(calls).toBe(0);
    expect(test.lines.join('\n')).not.toContain('alice');
  });
});
