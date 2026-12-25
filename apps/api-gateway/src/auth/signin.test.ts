import { Code, ConnectError, createRouterTransport } from '@connectrpc/connect';
import { AuthService } from '@ds/contracts/auth/v1/auth_service_pb.js';
import { createRpc } from '@ds/rpc';
import { pino } from 'pino';
import request from 'supertest';
import { describe, expect, it } from 'vitest';
import { createApp } from '../app.ts';

const credentials = { email: 'ada@example.com', password: 'correct horse' };

function setup(error?: Code) {
  const calls: { email: string; password: string }[] = [];
  const auth = createRouterTransport(({ service }) => {
    service(AuthService, {
      signin: ({ email, password }) => {
        calls.push({ email, password });
        if (error) throw new ConnectError('wrong password for ada', error);
        return { accessToken: 'signed.access.token', expiresAt: { seconds: 1_800_000_000n } };
      },
    });
  });
  const app = createApp({ rpc: createRpc({ auth }), logger: pino({ level: 'silent' }) });
  return { app, calls };
}

describe('POST /auth/signin', () => {
  it('exchanges credentials for a bearer token that is never cached', async () => {
    const { app, calls } = setup();
    const res = await request(app).post('/auth/signin').send(credentials);
    expect(res.status).toBe(200);
    expect(res.body).toEqual({
      accessToken: 'signed.access.token',
      tokenType: 'Bearer',
      expiresAt: '2027-01-15T08:00:00.000Z',
    });
    expect(res.headers['cache-control']).toBe('no-store');
    expect(calls).toEqual([credentials]);
  });

  it('answers wrong credentials with a generic 401', async () => {
    const res = await request(setup(Code.Unauthenticated).app)
      .post('/auth/signin')
      .send(credentials);
    expect(res.status).toBe(401);
    expect(res.type).toBe('application/problem+json');
    expect(res.body).toEqual({
      status: 401,
      code: 'unauthenticated',
      title: 'Authentication required',
    });
    expect(res.headers['www-authenticate']).toBe('Bearer');
  });

  it('rejects an invalid body without calling the service', async () => {
    const { app, calls } = setup();
    const res = await request(app).post('/auth/signin').send({ email: credentials.email });
    expect(res.status).toBe(400);
    expect(res.body.code).toBe('invalid_request');
    expect(calls).toHaveLength(0);
  });
});
