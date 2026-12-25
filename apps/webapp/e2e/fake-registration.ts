// POST /auth/signup and GET /users/{id} of the fake gateway.
import type { FakeRequest, FakeState } from './fake-state.ts';

const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export const signup = (
  state: FakeState,
  { headers, body }: FakeRequest,
  newId: () => string,
): [number, object] => {
  const key = `${headers['idempotency-key']} ${JSON.stringify(body)}`;
  const stored = state.replies.get(key);
  if (stored) return stored;
  const existing = state.users.get(body.email);
  if (existing && existing.status !== 'rejected') return state.problem('already_exists');
  const { name, email, password } = body;
  const user = { id: newId(), name, email, password, status: state.signupStatus };
  state.users.set(email, user);
  const reply: [number, object] = [202, { id: user.id, status: user.status }];
  state.replies.set(key, reply);
  return reply;
};

export const getUser = (state: FakeState, id: string): [number, object] => {
  if (!uuid.test(id)) return state.problem('invalid_request');
  const user = [...state.users.values()].find((candidate) => candidate.id === id);
  if (!user) return state.problem('not_found');
  const { name, status } = user;
  const profile = status === 'active' && { name, createdAt: '2026-03-14T10:00:00Z' };
  return [200, { id, status, ...profile }];
};
