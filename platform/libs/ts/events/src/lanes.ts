import type { Message } from '@platformatic/kafka';

interface Lane {
  queue: Message[];
  /** Records below this were already taken: a rebalance makes the client fetch them again. */
  next: bigint;
  stop: AbortController;
  running: Promise<void> | undefined;
}

const nameOf = (topic: string, partition: number) => `${topic}/${partition}`;

/** One queue per partition: in order within it, independent of the others. */
export function createLanes(work: (record: Message, signal: AbortSignal) => Promise<void>) {
  const lanes = new Map<string, Lane>();
  /** What a dropped lane was still doing, for its successor to wait on. */
  const ending = new Map<string, Promise<void>>();
  let queued = 0;

  async function run(lane: Lane, before: Promise<void> | undefined) {
    await before;
    for (let record = lane.queue.shift(); record; record = lane.queue.shift()) {
      queued--;
      if (lane.stop.signal.aborted) continue;
      await work(record, lane.stop.signal);
    }
    lane.running = undefined;
  }

  function drop(name: string, lane: Lane) {
    lane.stop.abort();
    queued -= lane.queue.splice(0).length;
    if (lane.running) ending.set(name, lane.running);
    lanes.delete(name);
  }

  return {
    add(record: Message) {
      const name = nameOf(record.topic, record.partition);
      let lane = lanes.get(name);
      if (!lane) {
        lane = { queue: [], next: 0n, stop: new AbortController(), running: undefined };
        lanes.set(name, lane);
      }
      if (record.offset < lane.next) return;
      lane.next = record.offset + 1n;
      lane.queue.push(record);
      queued++;
      lane.running ??= run(lane, ending.get(name));
    },
    queued: () => queued,
    /** Forgets the partitions that are no longer this member's. */
    keep(owns: (topic: string, partition: number) => boolean) {
      for (const [name, lane] of lanes) {
        const [topic = '', partition] = name.split('/');
        if (!owns(topic, Number(partition))) drop(name, lane);
      }
    },
    /** Cuts every wait and resolves once what is running has ended. */
    async stop() {
      for (const [name, lane] of lanes) drop(name, lane);
      await Promise.all(ending.values());
    },
  };
}
