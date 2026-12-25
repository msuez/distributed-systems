import { setTimeout as sleep } from 'node:timers/promises';
import { afterEach, expect, it } from 'vitest';
import { harness } from './testing/harness.ts';

let test: ReturnType<typeof harness>;
afterEach(() => test.close());

// The client reports some failures as an event of a stream it has not handed over yet. Without a
// listener that ends the process.
it('stops at any moment while it joins the group', async () => {
  test = harness();
  await test.createTopic();
  const uncaught: unknown[] = [];
  const record = (error: unknown) => uncaught.push(error);
  process.prependListener('uncaughtException', record);
  try {
    for (let delay = 0; delay < 150; delay += 3) {
      const consumption = test.start(async () => {});
      await sleep(delay);
      await consumption.close();
    }
  } finally {
    process.off('uncaughtException', record);
  }
  expect(uncaught).toEqual([]);
});
