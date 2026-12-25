import { listUsers } from './fake-directory.ts';
import type { FakeRequest, FakeState } from './fake-state.ts';

export const handle = (
  state: FakeState,
  { path, headers, body }: FakeRequest,
  newId: () => string,
): [number, object] => {
  const url = new URL(path, 'http://gateway');
  if (url.pathname === '/users') return listUsers(state, url.searchParams);
  if (path === '/auth/signup') {
    if (state.users.has(body.email)) return state.problem('already_exists');
    const user = { id: newId(), name: body.name, email: body.email, password: body.password };
    state.users.set(user.email, user);
    return [202, { id: user.id, status: 'pending' }];
  }
  if (path === '/auth/signin') {
    const user = state.users.get(body.email);
    if (!user || user.password !== body.password) return state.problem('unauthenticated');
    const accessToken = newId();
    state.tokens.set(accessToken, user);
    const expiresAt = new Date(Date.now() + 3_600_000).toISOString();
    return [200, { accessToken, tokenType: 'Bearer', expiresAt }];
  }
  const user = state.tokens.get(headers.authorization?.replace('Bearer ', '') ?? '');
  if (path !== '/users/me' || !user) return state.problem('unauthenticated');
  const { id, name, email } = user;
  return [200, { id, name, email, status: 'active', createdAt: '2026-03-14T10:00:00Z' }];
};
