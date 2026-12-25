import { Code } from '@connectrpc/connect';
import { UserStatus } from '@ds/contracts/auth/v1/auth_service_pb.js';
import request from 'supertest';
import { describe, expect, it } from 'vitest';
import { id, setup } from './directory.fixture.ts';

describe('GET /users/:id', () => {
  it('returns the public data of an active user, without authentication', async () => {
    const { app, calls } = setup();
    const res = await request(app).get(`/users/${id}`);
    expect(res.status).toBe(200);
    expect(res.body).toEqual({
      id,
      status: 'active',
      name: 'Ada',
      createdAt: '2027-01-15T08:00:00.005Z',
    });
    expect(calls).toEqual([{ userId: id }]);
  });

  it.each([
    [UserStatus.PENDING, 'pending'],
    [UserStatus.REJECTED, 'rejected'],
  ])('shows only id and status of a user in status %s', async (status, name) => {
    const res = await request(setup({ user: { userId: id, status } }).app).get(`/users/${id}`);
    expect(res.body).toEqual({ id, status: name });
  });

  it('answers 404 to an unknown user', async () => {
    const res = await request(setup({ error: Code.NotFound }).app).get(`/users/${id}`);
    expect(res.status).toBe(404);
    expect(res.type).toBe('application/problem+json');
    expect(res.body).toEqual({ status: 404, code: 'not_found', title: 'Not found' });
  });

  it('answers 400 to an id that is not a UUID, without calling the service', async () => {
    const { app, calls } = setup();
    const res = await request(app).get('/users/42');
    expect(res.status).toBe(400);
    expect(calls).toHaveLength(0);
  });

  it('answers 503 when the service is unavailable', async () => {
    const res = await request(setup({ error: Code.Unavailable }).app).get(`/users/${id}`);
    expect(res.status).toBe(503);
  });

  it('leaves /users/me to the profile route, which needs a token', async () => {
    const { app, calls } = setup();
    const res = await request(app).get('/users/me');
    expect(res.status).toBe(401);
    expect(calls).toHaveLength(0);
  });
});
