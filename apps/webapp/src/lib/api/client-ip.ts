// The gateway rate-limits on the last entry. The ingress appends it; earlier ones are
// written by the client and must not travel further.
export const forwardedHeaders = (incoming: string | null): Record<string, string> => {
  const last = incoming?.split(',').at(-1)?.trim();
  return last ? { 'X-Forwarded-For': last } : {};
};
