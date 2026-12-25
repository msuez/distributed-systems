import { describe, expect, it, vi } from 'vitest';
import type { UserProfile } from '@/lib/api/contract';
import { resolveSession } from './guard';

const user: UserProfile = {
  id: '1',
  name: 'Ada',
  email: 'ada@example.com',
  status: 'active',
  createdAt: '2026-01-01T00:00:00Z',
};

describe('resolveSession', () => {
  it('asks to sign in without calling the API when there is no token', async () => {
    const load = vi.fn();
    expect(await resolveSession(undefined, load)).toEqual({ kind: 'signin' });
    expect(load).not.toHaveBeenCalled();
  });

  it('asks to sign in when the API rejects the token', async () => {
    const load = async () => ({ ok: false as const, code: 'unauthenticated' as const });
    expect(await resolveSession('stale', load)).toEqual({ kind: 'signin' });
  });

  it('returns the user the API reports', async () => {
    const load = vi.fn(async () => ({ ok: true as const, data: user }));
    expect(await resolveSession('token', load)).toEqual({ kind: 'user', user });
    expect(load).toHaveBeenCalledWith('token');
  });

  it.each(['service_unavailable', 'rate_limited', 'internal_error'] as const)(
    'keeps the session on %s',
    async (code) => {
      const load = async () => ({ ok: false as const, code });
      expect(await resolveSession('token', load)).toEqual({ kind: 'unavailable', code });
    },
  );
});
