/** A consumer to be killed: it reports the record it got and never finishes it. */

import { consume } from '../consume.ts';
import { FAST } from './harness.ts';
import { brokers } from './kafka.ts';
import { recordingLogger } from './logger.ts';

const { TEST_GROUP = '', TEST_TOPIC = '' } = process.env;

consume(
  TEST_GROUP,
  {
    'identity.user.registered.v1': async ({ userId }) => {
      process.stdout.write(`handling ${userId}\n`);
      await new Promise(() => {});
    },
  },
  {
    brokers,
    logger: recordingLogger().logger,
    testing: { ...FAST, topicName: () => TEST_TOPIC },
  },
);
