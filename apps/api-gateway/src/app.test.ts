import { Code, ConnectError, createRouterTransport } from '@connectrpc/connect';
import { AuthService, UserStatus } from '@ds/contracts/auth/v1/auth_service_pb.js';
import { createRpc } from '@ds/rpc';
import { pino } from 'pino';
import request from 'supertest';
import { describe, expect, it } from 'vitest';
import { createApp } from './app.ts';

const body = { name: 'Ada', email: 'ada@example.com', password: 'correct horse' };
const id = '0197f5a0-0000-7000-8000-000000000001';

function setup(outcome: { replayed?: boolean; error?: Code } = {}) {
  const keys: (string | null)[] = [];
  const transport = createRouterTransport(({ service }) => {
    service(AuthService, {
      signup: (_request, context) => {
        keys.push(context.requestHeader.get('idempotency-key'));
        if (outcome.error) throw new ConnectError('details', outcome.error);
        return { userId: id, status: UserStatus.ACTIVE, replayed: outcome.replayed ?? false };
      },
    });
  });
  const app = createApp({ rpc: createRpc({ auth: transport }), logger: pino({ level: 'silent' }) });
  return { app, keys };
}

describe('POST /auth/signup', () => {
  it('accepts a registration', async () => {
    const { app, keys } = setup();
    const res = await request(app)
      .post('/auth/signup')
      .set('Idempotency-Key', 'client-key-0123456789')
      .send(body);
    expect(res.status).toBe(202);
    expect(res.body).toEqual({ id, status: 'active' });
    expect(res.headers).not.toHaveProperty('idempotency-replayed');
    expect(keys).toEqual(['client-key-0123456789']);
  });

  it('creates a key when the client sends none', async () => {
    const { app, keys } = setup();
    await request(app).post('/auth/signup').send(body).expect(202);
    expect(keys[0]).toMatch(/^[\w-]{16,}$/);
  });

  it('marks a replayed response', async () => {
    const res = await request(setup({ replayed: true }).app)
      .post('/auth/signup')
      .send(body);
    expect(res.headers['idempotency-replayed']).toBe('true');
  });

  it.each([
    ['a missing field', { name: 'Ada' }, undefined],
    ['an unknown field', { ...body, role: 'admin' }, undefined],
    ['a control character', { ...body, name: 'a\u0000' }, undefined],
    ['a short key', body, 'short'],
  ])('rejects %s without calling the service', async (_name, payload, key) => {
    const { app, keys } = setup();
    const req = request(app).post('/auth/signup');
    if (key) req.set('Idempotency-Key', key);
    const res = await req.send(payload);
    expect(res.status).toBe(400);
    expect(res.type).toBe('application/problem+json');
    expect(res.body).toMatchObject({ status: 400, code: 'invalid_request' });
    expect(keys).toHaveLength(0);
  });

  it.each([
    [Code.InvalidArgument, 400, 'invalid_request'],
    [Code.AlreadyExists, 409, 'already_exists'],
    [Code.Aborted, 409, 'request_in_progress'],
    [Code.FailedPrecondition, 422, 'idempotency_key_reused'],
    [Code.Unavailable, 503, 'service_unavailable'],
    [Code.Internal, 500, 'internal_error'],
  ])('maps gRPC code %i to %i', async (error, status, code) => {
    const res = await request(setup({ error }).app).post('/auth/signup').send(body);
    expect(res.body).toMatchObject({ status, code });
    expect(res.status).toBe(status);
    if (status >= 500) expect(JSON.stringify(res.body)).not.toContain('details');
  });

  it('rejects malformed JSON as a client error', async () => {
    const req = request(setup().app).post('/auth/signup').type('json').send('{');
    expect((await req).status).toBe(400);
  });
});

describe('documentation and operations', () => {
  it('serves Swagger UI at /docs', async () => {
    const res = await request(setup().app).get('/docs/').expect(200);
    expect(res.text).toContain('swagger-ui');
  });

  it('reports liveness and unknown routes', async () => {
    const { app } = setup();
    await request(app).get('/healthz').expect(200);
    const res = await request(app).get('/nope').expect(404);
    expect(res.body.code).toBe('not_found');
  });
});
