import type { ApiResult, ProblemCode, UserProfile } from '@/lib/api/contract';

export type Session =
  | { kind: 'signin' }
  | { kind: 'user'; user: UserProfile }
  | { kind: 'unavailable'; code: ProblemCode };

// Only the API's answer ends a session: an outage must not sign anybody out.
export const resolveSession = async (
  token: string | undefined,
  load: (token: string) => Promise<ApiResult<UserProfile>>,
): Promise<Session> => {
  if (!token) return { kind: 'signin' };
  const result = await load(token);
  if (result.ok) return { kind: 'user', user: result.data };
  if (result.code === 'unauthenticated') return { kind: 'signin' };
  return { kind: 'unavailable', code: result.code };
};
