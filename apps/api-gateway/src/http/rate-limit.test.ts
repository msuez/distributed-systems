import { Code, ConnectError, createRouterTransport } from '@connectrpc/connect';
import { AuthService, UserStatus } from '@ds/contracts/auth/v1/auth_service_pb.js';
import { createRpc } from '@ds/rpc';
import { pino } from 'pino';
import request from 'supertest';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createApp, type Dependencies } from '../app.ts';

const credentials = { email: 'ada@example.com', password: 'correct horse' };
const userId = '0198a2b4-7c1e-7000-8000-000000000001';
const registration = { name: 'Ada', ...credentials };

afterEach(() => vi.useRealTimers());

function setup(rateLimits?: Dependencies['rateLimits']) {
  const calls: string[] = [];
  const lines: string[] = [];
  const auth = createRouterTransport(({ service }) => {
    service(AuthService, {
      signin: () => {
        calls.push('signin');
        throw new ConnectError('wrong password', Code.Unauthenticated);
      },
      signup: () => {
        calls.push('signup');
        return { userId: 'u1', status: UserStatus.ACTIVE };
      },
      listUsers: () => ({ users: [] }),
      getUser: () => ({ user: { userId, status: UserStatus.PENDING } }),
    });
  });
  const app = createApp({
    rpc: createRpc({ auth }),
    logger: pino({ level: 'info' }, { write: (line) => lines.push(line) }),
    ...(rateLimits && { rateLimits }),
  });
  const signin = (forwardedFor = '203.0.113.7', body: object = credentials) =>
    request(app).post('/auth/signin').set('X-Forwarded-For', forwardedFor).send(body);
  const signup = () => request(app).post('/auth/signup').send(registration);
  const read = (path: string, forwardedFor = '203.0.113.7') =>
    request(app).get(path).set('X-Forwarded-For', forwardedFor);
  return { app, signin, signup, read, calls, lines };
}

describe('rate limits', () => {
  it('allows ten sign-ins a minute and then answers 429 without calling the service', async () => {
    const { signin, calls } = setup();
    for (let i = 0; i < 10; i++) await signin().expect(401);
    const res = await signin();
    expect(res.status).toBe(429);
    expect(res.type).toBe('application/problem+json');
    expect(res.body).toEqual({ status: 429, code: 'rate_limited', title: 'Too many requests' });
    expect(res.headers['retry-after']).toMatch(/^([1-9]|[1-5]\d|60)$/);
    expect(calls).toHaveLength(10);
  });

  it('allows thirty registrations a minute', async () => {
    const { signup, calls } = setup();
    for (let i = 0; i < 30; i++) await signup().expect(202);
    await signup().expect(429);
    expect(calls).toHaveLength(30);
  });

  it('allows three hundred reads of users a minute, whichever they are', async () => {
    const { app, read } = setup({ reads: 3 });
    await read('/users').expect(200);
    await read(`/users/${userId}`).expect(200);
    await read('/users/me').expect(401);
    const refused = await read('/users');
    expect(refused.status).toBe(429);
    expect(refused.headers['retry-after']).toMatch(/^\d+$/);
    await read('/users', '203.0.113.8').expect(200);
    await request(app).get('/healthz').expect(200);
  });

  it('limits everything a client asks for together, known or not, but no health check', async () => {
    const { app, read } = setup({ total: 3 });
    await read('/nothing').expect(404);
    await read('/users').expect(200);
    await request(app).post('/nothing').set('X-Forwarded-For', '203.0.113.7').expect(404);
    await read('/nothing').expect(429);
    await read('/docs/').expect(429);
    await read('/nothing', '203.0.113.8').expect(404);
    await request(app).get('/readyz').set('X-Forwarded-For', '203.0.113.7').expect(200);
  });

  it('counts each route on its own', async () => {
    const { signin, signup } = setup({ signin: 1, signup: 1 });
    await signin().expect(401);
    await signin().expect(429);
    await signup().expect(202);
    await signup().expect(429);
  });

  it('tells the client the seconds left, and lets it in again afterwards', async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    const { signin } = setup({ signin: 1 });
    await signin().expect(401);
    vi.advanceTimersByTime(45_000);
    expect((await signin()).headers['retry-after']).toBe('15');
    vi.advanceTimersByTime(14_999);
    expect((await signin()).headers['retry-after']).toBe('1');
    vi.advanceTimersByTime(1);
    await signin().expect(401);
  });

  it('limits before validating the body', async () => {
    const { app, signin } = setup({ signin: 2 });
    await signin('203.0.113.7', {}).expect(400);
    await signin('203.0.113.7', {}).expect(400);
    await signin().expect(429);
    const malformed = request(app)
      .post('/auth/signin')
      .set('X-Forwarded-For', '203.0.113.7')
      .type('json')
      .send('{');
    expect((await malformed).status).toBe(429);
  });

  it.each(['/AUTH/SIGNIN', '/auth/signin/'])('cannot be evaded as %s', async (path) => {
    const { app, signin, calls } = setup({ signin: 1 });
    await signin().expect(401);
    await request(app)
      .post(path)
      .set('X-Forwarded-For', '203.0.113.7')
      .send(credentials)
      .expect(429);
    expect(calls).toHaveLength(1);
  });

  it('counts the last forwarded address, whatever the client put before it', async () => {
    const { signin } = setup({ signin: 1 });
    await signin('198.51.100.1, 203.0.113.7').expect(401);
    await signin('198.51.100.2, 203.0.113.7').expect(429);
    await signin('203.0.113.8').expect(401);
  });

  it('counts an IPv6 subnet as one client', async () => {
    const { signin } = setup({ signin: 1 });
    await signin('2001:db8:1:100::1').expect(401);
    await signin('2001:db8:1:1ff::2').expect(429);
    await signin('2001:db8:1:200::1').expect(401);
  });
});

describe('request log of refused requests', () => {
  it.each([
    [401, '/auth/signin', 1],
    [429, '/auth/signin', 2],
    [429, '/auth/signup', 2],
  ])('logs a %i with the route %s and no credentials', async (status, route, attempts) => {
    const { app, lines } = setup({ signin: 1, signup: 1 });
    for (let i = 0; i < attempts; i++) {
      await request(app)
        .post(route)
        .send(route.endsWith('up') ? registration : credentials);
    }
    expect(JSON.parse(lines.at(-1) ?? '{}')).toMatchObject({ route, status });
    expect(lines.join()).not.toMatch(/ada@example|correct horse/);
  });

  it('logs a refused token with the route and without the token', async () => {
    const { app, lines } = setup();
    await request(app).get('/users/me').auth('secret.token.value', { type: 'bearer' }).expect(401);
    expect(lines.map((line) => JSON.parse(line)).at(-1)).toMatchObject({
      route: '/users/me',
      status: 401,
    });
    expect(lines.join()).not.toContain('secret.token.value');
  });
});
