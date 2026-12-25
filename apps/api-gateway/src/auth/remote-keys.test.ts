import { createServer, type RequestListener, type Server } from 'node:http';
import type { AddressInfo } from 'node:net';
import { createRouterTransport } from '@connectrpc/connect';
import { AuthService, UserStatus } from '@ds/contracts/auth/v1/auth_service_pb.js';
import { createRpc } from '@ds/rpc';
import { pino } from 'pino';
import request from 'supertest';
import { afterEach, describe, expect, it } from 'vitest';
import { createApp } from '../app.ts';
import { remoteKeys } from './remote-keys.ts';
import { signingKey, userId } from './tokens.fixture.ts';

const servers: Server[] = [];
const close = (server: Server) => {
  server.closeAllConnections();
  return new Promise((resolve) => server.close(resolve));
};
afterEach(async () => {
  await Promise.all(servers.splice(0).map(close));
});

async function serve(handler: RequestListener) {
  const server = createServer(handler);
  servers.push(server);
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  const { port } = server.address() as AddressInfo;
  return { server, url: new URL(`http://127.0.0.1:${port}/.well-known/jwks.json`) };
}

const json =
  (body: () => unknown): RequestListener =>
  (_req, res) => {
    res.setHeader('content-type', 'application/json').end(JSON.stringify(body()));
  };

function setup(url: URL, timing = {}) {
  const calls: string[] = [];
  const auth = createRouterTransport(({ service }) => {
    service(AuthService, {
      getProfile: (req) => {
        calls.push(req.userId);
        return { userId, status: UserStatus.ACTIVE, createdAt: { seconds: 0n } };
      },
    });
  });
  const app = createApp({
    rpc: createRpc({ auth }),
    logger: pino({ level: 'silent' }),
    jwks: remoteKeys(url, timing),
  });
  const me = (token: string) => request(app).get('/users/me').auth(token, { type: 'bearer' });
  return { me, calls };
}

function expectUnavailable(res: request.Response) {
  expect(res.status).toBe(503);
  expect(res.body).toMatchObject({ status: 503, code: 'service_unavailable' });
  expect(res.headers).not.toHaveProperty('www-authenticate');
}

describe('remote verification keys', () => {
  it('verifies with the published keys and fetches them once', async () => {
    const key = await signingKey();
    let fetches = 0;
    const { url } = await serve(json(() => ({ keys: [key.jwk], fetches: ++fetches })));
    const { me } = setup(url);
    await me(await key.sign()).expect(200);
    await me(await key.sign()).expect(200);
    expect(fetches).toBe(1);
  });

  it('refetches for an unknown kid once the cooldown has passed', async () => {
    const [old, next] = [await signingKey('old'), await signingKey('next')];
    let keys = [old.jwk];
    const { url } = await serve(json(() => ({ keys })));
    const { me } = setup(url, { cooldownMs: 0 });
    await me(await old.sign()).expect(200);
    keys = [next.jwk];
    await me(await next.sign()).expect(200);
  });

  it('rejects an unknown kid without refetching during the cooldown', async () => {
    const [known, unknown] = [await signingKey('known'), await signingKey('unknown')];
    let fetches = 0;
    const { url } = await serve(json(() => ({ keys: [known.jwk], fetches: ++fetches })));
    const { me } = setup(url);
    await me(await known.sign()).expect(200);
    await me(await unknown.sign()).expect(401);
    expect(fetches).toBe(1);
  });

  it.each<[string, RequestListener]>([
    ['an error status', (_req, res) => res.writeHead(500).end()],
    ['a body that is not JSON', (_req, res) => res.end('<html>')],
    ['a body that is not a key set', json(() => ({ error: 'nope' }))],
    ['a broken key', json(() => ({ keys: [{ kty: 'EC', crv: 'P-256', kid: 'key-1' }] }))],
    ['no answer in time', () => {}],
  ])('answers 503 on %s', async (_name, handler) => {
    const key = await signingKey();
    const { url } = await serve(handler);
    const { me, calls } = setup(url, { timeoutMs: 100 });
    expectUnavailable(await me(await key.sign()));
    expect(calls).toHaveLength(0);
  });

  it('answers 503 when the key server is unreachable', async () => {
    const key = await signingKey();
    const { server, url } = await serve(() => {});
    await close(server);
    const { me, calls } = setup(url);
    expectUnavailable(await me(await key.sign()));
    expect(calls).toHaveLength(0);
  });

  it('gives up on a silent key server after two seconds by default', async () => {
    const key = await signingKey();
    const { url } = await serve(() => {});
    const start = performance.now();
    expectUnavailable(await setup(url).me(await key.sign()));
    expect(performance.now() - start).toBeLessThan(3_000);
  });
});
