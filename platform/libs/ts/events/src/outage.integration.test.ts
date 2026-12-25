import { randomUUIDv7 } from 'node:crypto';
import { setTimeout as sleep } from 'node:timers/promises';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';
import { consume } from './consume.ts';
import { FAST } from './testing/harness.ts';
import { testTopic, userRegistered } from './testing/kafka.ts';
import { recordingLogger } from './testing/logger.ts';
import { ownKafka } from './testing/own-kafka.ts';
import type { Consumption } from './types.ts';

const wait = { timeout: 60_000 };
let broker: Awaited<ReturnType<typeof ownKafka>>;
let consumption: Consumption;

beforeAll(async () => {
  broker = await ownKafka();
}, 60_000);
afterAll(async () => {
  await consumption.close();
  broker.remove();
});

describe('a broker that is away', () => {
  it('is waited for at start, taken up again after a cut, and does not hold up close', async () => {
    const kafka = testTopic(broker.servers);
    const { logger, lines } = recordingLogger();
    const handled: string[] = [];
    consumption = consume(
      kafka.group,
      {
        'identity.user.registered.v1': async ({ userId }) => {
          handled.push(userId);
        },
      },
      { brokers: broker.servers, logger, testing: { ...FAST, topicName: () => kafka.topic } },
    );
    await vi.waitFor(() => expect(lines.join()).toContain('kafka unavailable'), wait);

    await broker.start();
    const [first, second] = [randomUUIDv7(), randomUUIDv7()];
    await vi.waitFor(() => kafka.send([userRegistered(first)]), wait);
    await vi.waitFor(() => expect(handled).toEqual([first]), wait);
    await vi.waitFor(async () => expect(await kafka.committed()).toContain(1), wait);

    broker.stop();
    await sleep(8000);
    await broker.start();
    await vi.waitFor(() => kafka.send([userRegistered(second)]), wait);
    await vi.waitFor(() => expect(handled).toEqual([first, second]), wait);

    broker.stop();
    await sleep(3000);
    const start = Date.now();
    await consumption.close();
    expect(Date.now() - start).toBeLessThan(17_000);
  }, 240_000);
});
