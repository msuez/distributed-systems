import type { ProblemCode } from '@/lib/api/contract';

const messages: Partial<Record<ProblemCode, string>> = {
  already_exists: 'An account with this email already exists. Try signing in instead.',
  request_in_progress: 'Your previous request is still being processed. Try again in a moment.',
  idempotency_key_reused: 'That attempt could not be repeated. Submit the form again.',
  invalid_request: 'Some details were not accepted. Check them and try again.',
  service_unavailable: 'The service is unavailable right now. Try again in a moment.',
  unauthenticated: 'Incorrect email or password.',
};

export const errorMessage = (code: ProblemCode, retryAfter?: number): string => {
  if (code === 'rate_limited') {
    const wait = retryAfter ? `in ${retryAfter} seconds` : 'in a moment';
    return `Too many attempts. Try again ${wait}.`;
  }
  return messages[code] ?? 'Something went wrong. Try again.';
};
