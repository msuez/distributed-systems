// Outcomes after which the same request may still be in flight or was never processed.
const retryable = new Set([
  'service_unavailable',
  'request_in_progress',
  'rate_limited',
  'internal_error',
]);

export const createKeyTracker = (generate: () => string) => {
  let attempt: { key: string; values: string } | undefined;

  return {
    keyFor: (values: string[]): string => {
      const fingerprint = JSON.stringify(values);
      if (attempt?.values !== fingerprint) attempt = { key: generate(), values: fingerprint };
      return attempt.key;
    },
    settle: (code: string | undefined): void => {
      if (!code || !retryable.has(code)) attempt = undefined;
    },
  };
};
