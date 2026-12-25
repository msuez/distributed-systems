import { setTimeout as sleep } from 'node:timers/promises';

/** False when the signal cut the wait short. */
export const pause = (ms: number, signal: AbortSignal) =>
  sleep(ms, true, { signal }).catch(() => false);
