const BUDGET_MS = 90_000;

/**
 * Milliseconds to wait before the next status check, or null to stop asking.
 * `elapsedMs` counts only the time the page was visible.
 */
export const nextDelay = (elapsedMs: number, retryAfter = 0): number | null => {
  if (elapsedMs >= BUDGET_MS) return null;
  const pace = elapsedMs < 10_000 ? 1000 : elapsedMs < 30_000 ? 2000 : 5000;
  return Math.max(pace, retryAfter * 1000);
};
