export interface Schedule {
  /** The wait before each retry; the last one repeats. */
  retryDelaysMs: readonly number[];
  /** No retry starts once this long has passed since the record was first tried. */
  giveUpAfterMs: number;
}

export const SCHEDULE: Schedule = {
  retryDelaysMs: [1000, 5000, 30_000, 60_000],
  giveUpAfterMs: 5 * 60_000,
};

const JITTER = 0.2;

/** How long to wait before the next try, or undefined when the record has to be given up. */
export function retryDelay(
  { retryDelaysMs, giveUpAfterMs }: Schedule,
  retry: number,
  elapsedMs: number,
  random: () => number = Math.random,
): number | undefined {
  if (elapsedMs >= giveUpAfterMs) return undefined;
  const delay = retryDelaysMs[Math.min(retry, retryDelaysMs.length - 1)];
  return delay === undefined ? undefined : Math.round(delay * (1 - JITTER + 2 * JITTER * random()));
}
