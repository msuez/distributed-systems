import { Code } from '@connectrpc/connect';
import request from 'supertest';
import { describe, expect, it } from 'vitest';
import { id, setup } from './directory.fixture.ts';

const summary = { id, name: 'Ada', createdAt: '2027-01-15T08:00:00.005Z' };

describe('GET /users', () => {
  it('returns the first page without authentication, with the default size', async () => {
    const { app, calls } = setup({ nextPageToken: 'next' });
    const res = await request(app).get('/users');
    expect(res.status).toBe(200);
    expect(res.body).toEqual({ users: [summary], nextCursor: 'next' });
    expect(calls).toEqual([{ pageSize: 20, pageToken: '' }]);
  });

  it('passes limit and cursor on, and omits nextCursor on the last page', async () => {
    const { app, calls } = setup();
    const res = await request(app).get('/users?limit=50&cursor=abc');
    expect(res.body).toEqual({ users: [summary] });
    expect(calls).toEqual([{ pageSize: 50, pageToken: 'abc' }]);
  });

  it.each([
    'limit=0',
    'limit=51',
    'limit=ten',
    'limit=1.5',
    'cursor=',
    `cursor=${'a'.repeat(129)}`,
  ])('answers 400 to %s without calling the service', async (query) => {
    const { app, calls } = setup();
    const res = await request(app).get(`/users?${query}`);
    expect(res.status).toBe(400);
    expect(res.body.code).toBe('invalid_request');
    expect(calls).toHaveLength(0);
  });

  it.each([
    [Code.InvalidArgument, 400, 'invalid_request'],
    [Code.Unavailable, 503, 'service_unavailable'],
    // An older auth-service during a rollout.
    [Code.Unimplemented, 503, 'service_unavailable'],
    [Code.Internal, 500, 'internal_error'],
  ])('answers a service error %s with %s', async (error, status, code) => {
    const res = await request(setup({ error }).app).get('/users?cursor=abc');
    expect(res.status).toBe(status);
    expect(res.body.code).toBe(code);
  });
});
