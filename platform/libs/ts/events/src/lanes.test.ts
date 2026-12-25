import type { Message } from '@platformatic/kafka';
import { describe, expect, it, vi } from 'vitest';
import { createLanes } from './lanes.ts';

const record = (partition: number, offset: number) =>
  ({ topic: 't', partition, offset: BigInt(offset) }) as Message;

function recording() {
  const done: string[] = [];
  const gates = new Map<string, () => void>();
  const lanes = createLanes(async (r) => {
    const name = `${r.partition}:${r.offset}`;
    done.push(name);
    await new Promise<void>((resolve) => gates.set(name, resolve));
  });
  return { lanes, done, finish: (name: string) => gates.get(name)?.() };
}

describe('lanes', () => {
  it('works through a partition in order and takes a record fetched twice only once', async () => {
    const { lanes, done, finish } = recording();
    for (const offset of [0, 1, 0, 1]) lanes.add(record(0, offset));
    lanes.add(record(1, 0));
    await vi.waitFor(() => expect(done).toEqual(['0:0', '1:0']));
    finish('0:0');
    await vi.waitFor(() => expect(done).toEqual(['0:0', '1:0', '0:1']));
    expect(lanes.queued()).toBe(0);
  });

  it('drops a partition that moved away, and finishes its work before taking it again', async () => {
    const { lanes, done, finish } = recording();
    lanes.add(record(0, 0));
    lanes.add(record(0, 1));
    await vi.waitFor(() => expect(done).toEqual(['0:0']));
    lanes.keep(() => false);
    lanes.add(record(0, 0));
    await vi.waitFor(() => expect(done).toEqual(['0:0']));
    finish('0:0');
    await vi.waitFor(() => expect(done).toEqual(['0:0', '0:0']));
    expect(lanes.queued()).toBe(0);
  });
});
