// Telemetry turned on against a fresh receiver, for the tests of one process.
import { type StartOptions, start } from '../start.ts';
import { startReceiver } from './receiver.ts';

export async function startSession(options: StartOptions = {}) {
  const receiver = await startReceiver();
  Object.assign(process.env, receiver.env);
  const shutdown = start('test', options);
  return {
    ...receiver,
    /** Sends what is pending, after which it can be asserted on. */
    flush: shutdown,
    async close() {
      await shutdown();
      for (const name of Object.keys(receiver.env)) delete process.env[name];
      await receiver.close();
    },
  };
}
