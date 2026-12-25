import type { UnitOfWork } from './ports.ts';

const KEPT_MS = 7 * 24 * 60 * 60 * 1000;

/** The smallest UUIDv7 of an instant: its first 48 bits are the time in milliseconds. */
function firstIdAt(time: number) {
  const hex = time.toString(16).padStart(12, '0');
  return `${hex.slice(0, 8)}-${hex.slice(8)}-7000-8000-000000000000`;
}

/** Forgets messages created over 7 days ago, in small transactions. */
export const purgeInbox = (work: UnitOfWork) => async () => {
  const limit = firstIdAt(Date.now() - KEPT_MS);
  while ((await work.run(({ inbox }) => inbox.purgeBefore(limit))) > 0);
};
