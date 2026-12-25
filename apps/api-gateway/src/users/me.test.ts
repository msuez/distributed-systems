import { Code, ConnectError, createRouterTransport } from '@connectrpc/connect';
import { AuthService, UserStatus } from '@ds/contracts/auth/v1/auth_service_pb.js';
import { createRpc } from '@ds/rpc';
import { createLocalJWKSet, SignJWT } from 'jose';
import { pino } from 'pino';
import request from 'supertest';
import { beforeAll, describe, expect, it } from 'vitest';
import { createApp } from '../app.ts';
import { signingKey, userId } from '../auth/tokens.fixture.ts';

let key: Awaited<ReturnType<typeof signingKey>>;
let stranger: typeof key;
beforeAll(async () => {
  key = await signingKey();
  stranger = await signingKey();
});

function setup(error?: Code) {
  const calls: { userId: string; sessionVersion: number }[] = [];
  const auth = createRouterTransport(({ service }) => {
    service(AuthService, {
      getProfile: (req) => {
        calls.push({ userId: req.userId, sessionVersion: req.sessionVersion });
        if (error) throw new ConnectError('session revoked', error);
        return {
          userId,
          name: 'Ada',
          email: 'ada@example.com',
          status: UserStatus.ACTIVE,
          createdAt: { seconds: 1_800_000_000n, nanos: 5_000_000 },
        };
      },
    });
  });
  const app = createApp({
    rpc: createRpc({ auth }),
    logger: pino({ level: 'silent' }),
    jwks: createLocalJWKSet({ keys: [key.jwk] }),
  });
  return { app, calls };
}

const me = (app: ReturnType<typeof setup>['app'], authorization?: string) => {
  const req = request(app).get('/users/me');
  return authorization === undefined ? req : req.set('Authorization', authorization);
};

function expectUnauthenticated(res: request.Response) {
  expect(res.status).toBe(401);
  expect(res.type).toBe('application/problem+json');
  expect(res.body).toEqual({
    status: 401,
    code: 'unauthenticated',
    title: 'Authentication required',
  });
  expect(res.headers['www-authenticate']).toBe('Bearer');
}

const past = () => Math.floor(Date.now() / 1000) - 60;

describe('GET /users/me', () => {
  it('returns the profile of the token subject, never cached', async () => {
    const { app, calls } = setup();
    const res = await me(app, `Bearer ${await key.sign()}`);
    expect(res.status).toBe(200);
    expect(res.body).toEqual({
      id: userId,
      name: 'Ada',
      email: 'ada@example.com',
      status: 'active',
      createdAt: '2027-01-15T08:00:00.005Z',
    });
    expect(res.headers['cache-control']).toBe('no-store');
    expect(calls).toEqual([{ userId, sessionVersion: 3 }]);
  });

  it.each([
    ['no header', undefined],
    ['another scheme', 'Basic YWRhOnB3'],
    ['a scheme that only mentions bearer', 'Basic bearer'],
    ['no token', 'Bearer '],
    ['garbage', 'Bearer not-a-jwt'],
  ])('rejects %s without calling the service', async (_name, authorization) => {
    const { app, calls } = setup();
    expectUnauthenticated(await me(app, authorization));
    expect(calls).toHaveLength(0);
  });

  it.each([
    ['an expired token', () => key.sign({ exp: past() })],
    ['another issuer', () => key.sign({ iss: 'someone' })],
    ['another audience', () => key.sign({ aud: 'someone' })],
    ['a missing exp', () => key.sign({ exp: undefined })],
    ['a missing sub', () => key.sign({ sub: undefined })],
    ['an empty sub', () => key.sign({ sub: '' })],
    ['a missing sv', () => key.sign({ sv: undefined })],
    ['a textual sv', () => key.sign({ sv: '3' })],
    ['a fractional sv', () => key.sign({ sv: 1.5 })],
    ['an sv beyond int32', () => key.sign({ sv: 2 ** 40 })],
    ['a forged signature', () => stranger.sign()],
    [
      'another algorithm',
      () =>
        new SignJWT({ sub: userId, sv: 3 })
          .setProtectedHeader({ alg: 'HS256', kid: 'key-1' })
          .setIssuer('auth-service')
          .setAudience('api-gateway')
          .setExpirationTime('1h')
          .sign(new TextEncoder().encode('a'.repeat(32))),
    ],
  ])('rejects %s without calling the service', async (_name, token) => {
    const { app, calls } = setup();
    expectUnauthenticated(await me(app, `Bearer ${await token()}`));
    expect(calls).toHaveLength(0);
  });

  it('answers 401 when the service no longer accepts the session', async () => {
    const { app, calls } = setup(Code.Unauthenticated);
    expectUnauthenticated(await me(app, `Bearer ${await key.sign()}`));
    expect(calls).toHaveLength(1);
  });
});
