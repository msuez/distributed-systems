import { describe, expect, it } from 'vitest';
import { isFinal, isUserId, parseProgress, toProgress } from './progress';

const id = '0b6f3f0e-6d0c-4a1c-9a55-2a5d7f4c9e11';

describe('signup progress', () => {
  it('keeps only the status of the public user', () => {
    const data = { id, status: 'active' as const, name: 'Ada', createdAt: '2026-03-14T10:00:00Z' };
    expect(toProgress({ ok: true, data })).toEqual({ state: 'active' });
  });

  it('treats an unknown or refused id as unknown', () => {
    expect(toProgress({ ok: false, code: 'not_found' })).toEqual({ state: 'unknown' });
    expect(toProgress({ ok: false, code: 'invalid_request' })).toEqual({ state: 'unknown' });
  });

  it('keeps waiting when the gateway cannot answer', () => {
    for (const code of ['service_unavailable', 'internal_error'] as const) {
      expect(toProgress({ ok: false, code })).toEqual({ state: 'unavailable' });
    }
    expect(toProgress({ ok: false, code: 'rate_limited', retryAfter: 30 })).toEqual({
      state: 'unavailable',
      retryAfter: 30,
    });
  });

  it('reads anything unexpected from the app as unavailable', () => {
    expect(parseProgress({ state: 'rejected' })).toEqual({ state: 'rejected' });
    expect(parseProgress({ state: 'deleted' })).toEqual({ state: 'unavailable' });
    expect(parseProgress(null)).toEqual({ state: 'unavailable' });
  });

  it('is final once the answer cannot change', () => {
    const final = ['active', 'rejected', 'unknown', 'pending', 'unavailable'] as const;
    expect(final.map((state) => isFinal({ state }))).toEqual([true, true, true, false, false]);
  });

  it('recognizes a well formed user id', () => {
    expect(isUserId(id)).toBe(true);
    expect(isUserId('nonsense')).toBe(false);
    expect(isUserId(`${id}/../me`)).toBe(false);
  });
});
