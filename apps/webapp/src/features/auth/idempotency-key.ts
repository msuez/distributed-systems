// Outcomes after which the same request may still be in flight or was never processed.
const retryable = new Set([
  'service_unavailable',
  'request_in_progress',
  'rate_limited',
  'internal_error',
]);

export const isRetryable = (code: string) => retryable.has(code);

export const createKeyTracker = (generate: () => string) => {
  let attempt: { key: string; values: string } | undefined;

  return {
    /** `posted` is the key of an attempt made before the page hydrated, which may be under way. */
    keyFor: (values: string[], posted?: string): string => {
      const fingerprint = JSON.stringify(values);
      if (attempt?.values !== fingerprint) {
        attempt = { key: (!attempt && posted) || generate(), values: fingerprint };
      }
      return attempt.key;
    },
    settle: (code: string | undefined): void => {
      if (!code || !isRetryable(code)) attempt = undefined;
    },
  };
};
