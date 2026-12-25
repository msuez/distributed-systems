import { createRpc, grpcTransport } from '@ds/rpc';
import { logDestination } from '@ds/telemetry';
import { startSession } from '@ds/telemetry/testing/session.ts';
import { pino } from 'pino';
import request from 'supertest';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { createApp } from '../app.ts';
import { signingKey } from '../auth/tokens.fixture.ts';
import { person, startFakeAuth, tokens } from '../testing/fake-auth.ts';

const traceId = '4bf92f3577b34da6a3ce929d0e0e4736';
const traceparent = `00-${traceId}-00f067aa0ba902b7-01`;

let auth: Awaited<ReturnType<typeof startFakeAuth>>;
let session: Awaited<ReturnType<typeof startSession>>;
let app: ReturnType<typeof createApp>;

beforeEach(async () => {
  auth = await startFakeAuth();
  session = await startSession();
  const logger = pino({}, logDestination({ write: () => {} }));
  app = createApp({ rpc: createRpc({ auth: grpcTransport(auth.url) }), logger });
});
afterEach(async () => {
  await session.close();
  auth.close();
});

const server = () => session.spans().filter((span) => span.kind === 2);

describe('gateway telemetry', () => {
  it('continues the caller trace through the gRPC call and the log record', async () => {
    const { name, email, password } = person;
    await request(app)
      .post('/auth/signup')
      .set('traceparent', traceparent)
      .send({ name, email, password })
      .expect(202);
    await session.flush();

    const [span] = server();
    expect(span).toMatchObject({
      name: 'POST /auth/signup',
      traceId,
      parentSpanId: '00f067aa0ba902b7',
      attributes: {
        'http.request.method': 'POST',
        'http.route': '/auth/signup',
        'http.response.status_code': 202,
      },
    });
    const client = session.spans().find((s) => s.kind === 3);
    expect(client).toMatchObject({ traceId, parentSpanId: span?.spanId });
    expect(session.logs()).toContainEqual(
      expect.objectContaining({ body: 'request', traceId, spanId: span?.spanId }),
    );
    expect(session.metrics()).toContainEqual(
      expect.objectContaining({
        name: 'http.server.request.duration',
        unit: 's',
        attributes: expect.objectContaining({ 'http.route': '/auth/signup' }),
      }),
    );
    for (const secret of Object.values(person)) expect(session.text()).not.toContain(secret);
  });

  it('keeps the rescue token out of every signal, whatever the answer', async () => {
    const answers = { [tokens.good]: 204, [tokens.unknown]: 404, [tokens.refused]: 400 };
    for (const [token, status] of Object.entries(answers)) {
      await request(app)
        .post(`/auth/recovery/${token}`)
        .send({ password: person.password })
        .expect(status);
    }
    await request(app)
      .post('/auth/recovery/nope')
      .send({ password: 'x'.repeat(12) })
      .expect(400);
    await request(app).get(`/elsewhere/${tokens.good}?token=${tokens.good}`).expect(404);
    await session.flush();

    expect(server().map((span) => span.name)).toEqual([
      ...Array(4).fill('POST /auth/recovery/{rescue_token}'),
      'GET',
    ]);
    for (const secret of [...Object.values(tokens), person.password, person.email, 'nope']) {
      expect(session.text()).not.toContain(secret);
    }
  });

  it('marks a server error, and leaves health checks and Swagger untraced', async () => {
    const bearer = `Bearer ${await (await signingKey()).sign()}`;
    await request(app).get('/users/me').set('Authorization', bearer).expect(503);
    await request(app).get('/healthz').expect(200);
    await request(app).get('/readyz').expect(200);
    await request(app).get('/docs/swagger-ui.css').expect(200);
    await session.flush();
    expect(server()).toEqual([expect.objectContaining({ name: 'GET /users/me', status: 2 })]);
  });
});
