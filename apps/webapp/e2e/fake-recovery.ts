// POST /auth/recovery and POST /auth/recovery/{rescue_token} of the fake gateway.
import type { FakeRequest, FakeState } from './fake-state.ts';

const keyShape = /^[A-Za-z0-9_-]{16,128}$/;

// The stored outcome of a key, or undefined when the request is new.
const keyed = (state: FakeState, { path, headers, body }: FakeRequest, success: number) => {
  const key = String(headers['idempotency-key'] ?? '');
  if (!keyShape.test(key)) return state.problem('invalid_request');
  const sent = JSON.stringify([path, body]);
  const first = state.keys.get(key);
  if (first === undefined) return undefined;
  return first === sent
    ? ([success] as [number, object?])
    : state.problem('idempotency_key_reused');
};

const remember = (state: FakeState, { path, headers, body }: FakeRequest) =>
  state.keys.set(String(headers['idempotency-key']), JSON.stringify([path, body]));

export const requestRecovery = (state: FakeState, request: FakeRequest): [number, object?] => {
  const stored = keyed(state, request, 202);
  if (stored) return stored;
  remember(state, request);
  return [202];
};

export const resetPassword = (
  state: FakeState,
  token: string,
  request: FakeRequest,
): [number, object?] => {
  const stored = keyed(state, request, 204);
  if (stored) return stored;
  const user = state.links.get(token);
  if (!user) return state.problem('not_found');
  user.password = request.body.password;
  state.links.clear();
  state.tokens.clear();
  remember(state, request);
  return [204];
};
