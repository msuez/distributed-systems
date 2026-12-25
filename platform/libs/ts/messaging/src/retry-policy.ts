const RETRIES = ['.retry.1s', '.retry.5s', '.retry.30s'] as const;
const JITTER = 0.2;
const UUID_V7 = /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;

/** Where a failed message goes next, given the x-attempt header it arrived with. */
export function nextStep(
  header: unknown,
  delays: readonly [number, number, number],
  random: () => number = Math.random,
  /** Stay on the last retry queue instead of ever reaching the dead one. */
  forever = false,
): { suffix: string; attempt: string; expiration?: string } {
  const done = Number(header);
  const last = forever ? RETRIES.length - 1 : RETRIES.length;
  const retries = Number.isInteger(done) && done > 0 ? Math.min(done, last) : 0;
  const suffix = RETRIES[retries];
  const delay = delays[retries];
  if (!suffix || delay === undefined) return { suffix: '.dead', attempt: String(retries) };
  const expiration = String(Math.round(delay * (1 - JITTER + 2 * JITTER * random())));
  return { suffix, attempt: String(retries + 1), expiration };
}

export const isMessageId = (value: unknown): value is string =>
  typeof value === 'string' && UUID_V7.test(value);
