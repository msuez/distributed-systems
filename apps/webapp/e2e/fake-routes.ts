import { listUsers } from './fake-directory.ts';
import { requestRecovery, resetPassword } from './fake-recovery.ts';
import { getUser, signup } from './fake-registration.ts';
import type { FakeRequest, FakeState } from './fake-state.ts';

export const handle = (
  state: FakeState,
  { path, headers, body }: FakeRequest,
  newId: () => string,
): [number, object?] => {
  const url = new URL(path, 'http://gateway');
  if (url.pathname === '/users') return listUsers(state, url.searchParams);
  if (path === '/auth/recovery') return requestRecovery(state, { path, headers, body });
  const token = /^\/auth\/recovery\/([^/]+)$/.exec(path)?.[1];
  if (token) return resetPassword(state, token, { path, headers, body });
  if (path === '/auth/signup') return signup(state, { path, headers, body }, newId);
  if (path === '/auth/signin') {
    const user = state.users.get(body.email);
    if (user?.status !== 'active' || user.password !== body.password)
      return state.problem('unauthenticated');
    const accessToken = newId();
    state.tokens.set(accessToken, user);
    const expiresAt = new Date(Date.now() + 3_600_000).toISOString();
    return [200, { accessToken, tokenType: 'Bearer', expiresAt }];
  }
  const id = /^\/users\/(?!me$)([^/]+)$/.exec(url.pathname)?.[1];
  if (id) return getUser(state, id);
  const user = state.tokens.get(headers.authorization?.replace('Bearer ', '') ?? '');
  if (path !== '/users/me' || !user) return state.problem('unauthenticated');
  const { name, email } = user;
  return [200, { id: user.id, name, email, status: 'active', createdAt: '2026-03-14T10:00:00Z' }];
};
