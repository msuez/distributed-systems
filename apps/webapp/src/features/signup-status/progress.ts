import type { ApiResult, UserStatus } from '@/lib/api/contract';

/** Everything the browser is told about a registration. */
export type SignupProgress = {
  state: UserStatus | 'unknown' | 'unavailable';
  retryAfter?: number;
};

const states: SignupProgress['state'][] = [
  'pending',
  'active',
  'rejected',
  'unknown',
  'unavailable',
];

const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export const isUserId = (value: string) => uuid.test(value);

export const isFinal = ({ state }: SignupProgress) =>
  state !== 'pending' && state !== 'unavailable';

export const toProgress = (result: ApiResult<{ status: UserStatus }>): SignupProgress => {
  if (result.ok) return { state: result.data.status };
  if (result.code === 'not_found' || result.code === 'invalid_request') return { state: 'unknown' };
  const { retryAfter } = result;
  return { state: 'unavailable', ...(retryAfter && { retryAfter }) };
};

export const parseProgress = (value: unknown): SignupProgress => {
  const progress = value as SignupProgress | null;
  return progress && states.includes(progress.state) ? progress : { state: 'unavailable' };
};
