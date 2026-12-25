import { Code, ConnectError, createRouterTransport } from '@connectrpc/connect';
import { AuthService } from '@ds/contracts/auth/v1/auth_service_pb.js';
import { createRpc } from '@ds/rpc';
import { pino } from 'pino';
import request from 'supertest';
import { describe, expect, it } from 'vitest';
import { createApp } from '../app.ts';

const token = 'Zk3_token-that-only-its-owner-may-ever-see0'.padEnd(43, 'x').slice(0, 43);
const key = 'client-key-0123456789';
const password = 'a brand new password';

function setup(outcome: { error?: Code; replayed?: boolean } = {}) {
  const calls: object[] = [];
  const lines: string[] = [];
  const answer = (call: object) => {
    calls.push(call);
    if (outcome.error) throw new ConnectError('details', outcome.error);
    return { replayed: outcome.replayed ?? false };
  };
  const auth = createRouterTransport(({ service }) => {
    service(AuthService, {
      requestRecovery: ({ email }, { requestHeader }) =>
        answer({ email, key: requestHeader.get('idempotency-key') }),
      resetPassword: ({ rescueToken, newPassword }, { requestHeader }) =>
        answer({ rescueToken, newPassword, key: requestHeader.get('idempotency-key') }),
    });
  });
  const logger = pino({ level: 'info' }, { write: (line) => lines.push(line) });
  const app = createApp({
    rpc: createRpc({ auth }),
    logger,
    rateLimits: { recovery: 2, reset: 2 },
  });
  return { app, calls, lines };
}

describe('POST /auth/recovery', () => {
  const ask = (app: ReturnType<typeof createApp>) =>
    request(app).post('/auth/recovery').set('Idempotency-Key', key);

  it('accepts a request without a body in the answer', async () => {
    const { app, calls } = setup();
    const res = await ask(app).send({ email: 'ada@example.com' });
    expect(res.status).toBe(202);
    expect(res.text).toBe('');
    expect(calls).toEqual([{ email: 'ada@example.com', key }]);
  });

  it('marks a replayed response', async () => {
    const res = await ask(setup({ replayed: true }).app).send({ email: 'ada@example.com' });
    expect(res.headers['idempotency-replayed']).toBe('true');
  });

  it('limits the requests of one client', async () => {
    const { app } = setup();
    for (const status of [202, 202, 429]) {
      const res = await ask(app).send({ email: 'ada@example.com' });
      expect(res.status).toBe(status);
    }
  });
});

describe('POST /auth/recovery/:rescue_token', () => {
  const reset = (app: ReturnType<typeof createApp>, path = token) =>
    request(app).post(`/auth/recovery/${path}`).set('Idempotency-Key', key).send({ password });

  it('sets the password', async () => {
    const { app, calls } = setup();
    const res = await reset(app);
    expect(res.status).toBe(204);
    expect(calls).toEqual([{ rescueToken: token, newPassword: password, key }]);
  });

  it('answers 404 to a token that does not work', async () => {
    const res = await reset(setup({ error: Code.NotFound }).app);
    expect(res.status).toBe(404);
    expect(res.body.code).toBe('not_found');
  });

  it('refuses a malformed token without calling the service or repeating it', async () => {
    const { app, calls, lines } = setup();
    const res = await reset(app, 'not-a-real-token');
    expect(res.status).toBe(400);
    expect(calls).toHaveLength(0);
    expect(JSON.stringify(res.body) + lines.join()).not.toContain('not-a-real-token');
  });

  it.each([undefined, Code.NotFound, Code.Internal])(
    'never logs the token or the password (error %s)',
    async (error) => {
      const { app, lines } = setup(error ? { error } : {});
      for (let attempt = 0; attempt < 3; attempt++) await reset(app);
      expect(lines.length).toBeGreaterThanOrEqual(3);
      expect(lines.join()).toContain('/auth/recovery/{rescue_token}');
      expect(lines.join()).toContain('"status":429');
      expect(lines.join()).not.toContain(token);
      expect(lines.join()).not.toContain(password);
    },
  );
});
