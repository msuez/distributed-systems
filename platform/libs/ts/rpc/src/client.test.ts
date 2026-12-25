import {
  Code,
  ConnectError,
  createRouterTransport,
  type HandlerContext,
} from '@connectrpc/connect';
import { AuthService, UserStatus } from '@ds/contracts/auth/v1/auth_service_pb.js';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createRpc } from './index.ts';

const body = { name: 'Ada', email: 'ada@example.com', password: 'correct horse' };
const options = { idempotencyKey: 'key-0123456789abcdef' };
const ok = { userId: 'u1', status: UserStatus.ACTIVE };

function setup(
  handler: (attempt: number, context: HandlerContext) => typeof ok | Promise<typeof ok>,
) {
  const attempts: { at: number; key: string | null; timeoutMs: number | undefined }[] = [];
  const transport = createRouterTransport(({ service }) => {
    service(AuthService, {
      signup: (_request, context) => {
        attempts.push({
          at: Date.now(),
          key: context.requestHeader.get('idempotency-key'),
          timeoutMs: context.timeoutMs(),
        });
        return handler(attempts.length, context);
      },
    });
  });
  return { attempts, ...createRpc({ auth: transport }) };
}

const fail = (code: Code) => () => {
  throw new ConnectError('boom', code);
};

/** Settles a call while fake time advances. */
async function settle<T>(call: Promise<T>) {
  const settled = call.then(
    (value) => ({ value }),
    (error: unknown) => ({ code: ConnectError.from(error).code }),
  );
  await vi.advanceTimersByTimeAsync(5_000);
  return settled;
}

beforeEach(() => vi.useFakeTimers());
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

describe('rpcRequest', () => {
  it('returns the typed response', async () => {
    const { rpcRequest } = setup(() => ok);
    expect(await settle(rpcRequest('auth:signup', body, options))).toMatchObject({ value: ok });
  });

  it('retries a transient failure with the same idempotency key', async () => {
    const { rpcRequest, attempts } = setup((n) => (n < 3 ? fail(Code.Unavailable)() : ok));
    expect(await settle(rpcRequest('auth:signup', body, options))).toMatchObject({ value: ok });
    expect(attempts.map((a) => a.key)).toEqual(Array(3).fill(options.idempotencyKey));
  });

  it('gives up after three attempts', async () => {
    const { rpcRequest, attempts } = setup(fail(Code.Unavailable));
    expect(await settle(rpcRequest('auth:signup', body, options))).toEqual({
      code: Code.Unavailable,
    });
    expect(attempts).toHaveLength(3);
  });

  it('retries when the connection breaks during the call', async () => {
    const { rpcRequest, attempts } = setup((n) => (n < 2 ? fail(Code.Canceled)() : ok));
    expect(await settle(rpcRequest('auth:signup', body, options))).toMatchObject({ value: ok });
    expect(attempts).toHaveLength(2);
  });

  it('does not retry a business error', async () => {
    const { rpcRequest, attempts } = setup(fail(Code.AlreadyExists));
    expect(await settle(rpcRequest('auth:signup', body, options))).toEqual({
      code: Code.AlreadyExists,
    });
    expect(attempts).toHaveLength(1);
  });

  it('refuses a keyed method without an idempotency key', async () => {
    const { rpcRequest, attempts } = setup(() => ok);
    expect(await settle(rpcRequest('auth:signup', body))).toEqual({ code: Code.InvalidArgument });
    expect(attempts).toHaveLength(0);
  });

  it.each([
    [0, [0, 0]],
    [0.999, [100, 200]],
  ])('spreads backoff over the full interval (random=%s)', async (random, expected) => {
    vi.spyOn(Math, 'random').mockReturnValue(random);
    const { rpcRequest, attempts } = setup(fail(Code.Unavailable));
    await settle(rpcRequest('auth:signup', body, options));
    const gaps = attempts.slice(1).map((a, i) => a.at - (attempts[i]?.at ?? 0));
    gaps.forEach((gap, i) => {
      expect(Math.abs(gap - (expected[i] ?? 0))).toBeLessThanOrEqual(2);
    });
    expect(gaps).toHaveLength(2);
  });

  it('bounds each attempt to one second and the call to three', async () => {
    const { rpcRequest, attempts } = setup(() => new Promise(() => {}));
    const start = Date.now();
    let elapsed = 0;
    const call = rpcRequest('auth:signup', body, options).finally(() => {
      elapsed = Date.now() - start;
    });
    expect(await settle(call)).toEqual({ code: Code.DeadlineExceeded });
    expect(elapsed).toBeLessThanOrEqual(3_000);
    expect(attempts[0]?.timeoutMs).toBeLessThanOrEqual(1_000);
    expect(attempts.at(-1)?.timeoutMs).toBeLessThan(1_000);
  });

  it('opens the circuit, fails fast, then recovers after a probe', async () => {
    let healthy = false;
    const { rpcRequest, attempts } = setup(() => (healthy ? ok : fail(Code.Unavailable)()));
    const call = () => rpcRequest('auth:signup', body, options).catch(() => undefined);
    const burst = Array.from({ length: 30 }, call);
    await vi.advanceTimersByTimeAsync(400);
    await Promise.all(burst);
    const whenOpen = attempts.length;
    expect(whenOpen).toBe(30);

    healthy = true;
    await call();
    expect(attempts).toHaveLength(whenOpen);

    await vi.advanceTimersByTimeAsync(10_000);
    expect(await call()).toMatchObject(ok);
  });

  it.each([Code.AlreadyExists, Code.Internal])(
    'does not open the circuit on code %i',
    async (code) => {
      const { rpcRequest, attempts } = setup(fail(code));
      for (let i = 0; i < 40; i++) await rpcRequest('auth:signup', body, options).catch(() => {});
      expect(attempts).toHaveLength(40);
    },
  );

  it('counts business errors as healthy calls', async () => {
    vi.spyOn(Math, 'random').mockReturnValue(0);
    let code = Code.AlreadyExists;
    const { rpcRequest, attempts } = setup(() => fail(code)());
    const burst = async (size: number) => {
      const calls = Array.from({ length: size }, () =>
        rpcRequest('auth:signup', body, options).catch(() => {}),
      );
      await vi.advanceTimersByTimeAsync(10);
      await Promise.all(calls);
    };
    await burst(60);
    code = Code.Unavailable;
    await burst(8);
    expect(attempts).toHaveLength(60 + 8 * 3);
  });

  it('rejects calls over the in-flight limit', async () => {
    const { rpcRequest, attempts } = setup(() => new Promise(() => {}));
    const calls = Array.from({ length: 101 }, () =>
      settle(rpcRequest('auth:signup', body, options)),
    );
    await vi.advanceTimersByTimeAsync(0);
    expect(attempts).toHaveLength(100);
    expect(await calls[100]).toEqual({ code: Code.ResourceExhausted });
    await Promise.all(calls);
  });
});
