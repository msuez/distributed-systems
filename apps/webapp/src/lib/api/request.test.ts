import { afterEach, describe, expect, it, vi } from 'vitest';
import { apiRequest, apiSend } from './request';

const reply = (status: number, body: unknown, headers: Record<string, string> = {}) =>
  new Response(typeof body === 'string' ? body : JSON.stringify(body), { status, headers });

const stubFetch = (impl: typeof fetch) => vi.stubGlobal('fetch', vi.fn(impl));

afterEach(() => {
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
  vi.useRealTimers();
});

describe('apiRequest', () => {
  it('calls API_URL without caching and returns the body', async () => {
    vi.stubEnv('API_URL', 'http://gateway.test');
    stubFetch(async () => reply(200, { id: '1' }));
    expect(await apiRequest('/users/me')).toEqual({ ok: true, data: { id: '1' } });
    const [url, init] = vi.mocked(fetch).mock.calls[0] ?? [];
    expect(url).toBe('http://gateway.test/users/me');
    expect(init).toMatchObject({ cache: 'no-store' });
  });

  it('defaults to the local gateway', async () => {
    vi.stubEnv('API_URL', undefined);
    stubFetch(async () => reply(200, {}));
    await apiRequest('/users/me');
    expect(vi.mocked(fetch).mock.calls[0]?.[0]).toBe('http://localhost:8088/users/me');
  });

  it('reads the problem code and Retry-After', async () => {
    stubFetch(async () => reply(429, { code: 'rate_limited' }, { 'Retry-After': '30' }));
    expect(await apiRequest('/x')).toEqual({ ok: false, code: 'rate_limited', retryAfter: 30 });
  });

  it.each([
    [401, 'unauthenticated'],
    [429, 'rate_limited'],
    [502, 'service_unavailable'],
    [503, 'service_unavailable'],
    [504, 'service_unavailable'],
    [500, 'internal_error'],
    [418, 'internal_error'],
  ])('maps a %i without a problem body to %s', async (status, code) => {
    stubFetch(async () => reply(status, '<html>'));
    expect(await apiRequest('/x')).toEqual({ ok: false, code });
  });

  it('treats an unreadable success body as an internal error', async () => {
    stubFetch(async () => reply(200, 'nope'));
    expect(await apiRequest('/x')).toEqual({ ok: false, code: 'internal_error' });
  });

  it('maps a network failure to service_unavailable', async () => {
    stubFetch(async () => Promise.reject(new TypeError('fetch failed')));
    expect(await apiRequest('/x')).toEqual({ ok: false, code: 'service_unavailable' });
  });

  it('gives up after 5 seconds', async () => {
    const timeout = vi.spyOn(AbortSignal, 'timeout');
    timeout.mockReturnValueOnce(AbortSignal.abort(new DOMException('late', 'TimeoutError')));
    stubFetch(async (_url, init) => {
      init?.signal?.throwIfAborted();
      return reply(200, {});
    });
    expect(await apiRequest('/x')).toEqual({ ok: false, code: 'service_unavailable' });
    expect(timeout).toHaveBeenCalledWith(5000);
  });
});

describe('apiSend', () => {
  it.each([202, 204])('succeeds on a %i without a body', async (status) => {
    stubFetch(async () => new Response(null, { status }));
    expect(await apiSend('/x')).toEqual({ ok: true, data: undefined });
  });

  it('reads the problem of a failure', async () => {
    stubFetch(async () => reply(404, { code: 'not_found' }));
    expect(await apiSend('/x')).toEqual({ ok: false, code: 'not_found' });
  });

  it('maps a network failure to service_unavailable', async () => {
    stubFetch(async () => Promise.reject(new TypeError('fetch failed')));
    expect(await apiSend('/x')).toEqual({ ok: false, code: 'service_unavailable' });
  });
});
