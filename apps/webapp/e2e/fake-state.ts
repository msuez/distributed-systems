import type { IncomingHttpHeaders } from 'node:http';
import type { FakeListedUser } from './fake-directory.ts';

export type FakeStatus = 'pending' | 'active' | 'rejected';
export type FakeUser = {
  id: string;
  name: string;
  email: string;
  password: string;
  status: FakeStatus;
};
export type FakeRequest = {
  path: string;
  headers: IncomingHttpHeaders;
  body: { name: string; email: string; password: string };
};

const statuses: Record<string, number> = {
  invalid_request: 400,
  unauthenticated: 401,
  not_found: 404,
  already_exists: 409,
  request_in_progress: 409,
  rate_limited: 429,
  internal_error: 500,
  service_unavailable: 503,
  idempotency_key_reused: 422,
};

export const ada: FakeUser = {
  id: '0b6f3f0e-6d0c-4a1c-9a55-2a5d7f4c9e11',
  name: 'Ada Lovelace',
  email: 'ada@example.com',
  password: 'correct-horse-battery',
  status: 'active',
};

const listedAda = { id: ada.id, name: ada.name, createdAt: '2026-03-14T10:00:00Z' };

export const createState = () => {
  const state = {
    users: new Map<string, FakeUser>(),
    tokens: new Map<string, FakeUser>(),
    directory: [] as FakeListedUser[],
    // What a new registration answers, and the stored responses of idempotent retries.
    signupStatus: 'pending' as FakeStatus,
    replies: new Map<string, [number, object]>(),
    // Password recovery: the usable links, and the body first sent with each idempotency key.
    links: new Map<string, FakeUser>(),
    keys: new Map<string, string>(),
    requests: [] as FakeRequest[],
    failures: [] as string[],
    down: false,
    delayMs: 0,
    // Finishes (or not) the registration running in the background.
    settle: (email: string, status: FakeStatus) => {
      const user = state.users.get(email);
      if (!user) throw new Error(`no registration for ${email}`);
      user.status = status;
    },
    problem: (code: string): [number, object] => {
      const status = statuses[code] ?? 500;
      return [status, { title: code, status, code }];
    },
    reset: () => {
      state.users = new Map([[ada.email, { ...ada }]]);
      state.directory = [listedAda];
      state.tokens.clear();
      state.replies.clear();
      state.links.clear();
      state.keys.clear();
      state.signupStatus = 'pending';
      state.requests.length = 0;
      state.failures.length = 0;
      state.down = false;
      state.delayMs = 0;
    },
  };
  return state;
};

export type FakeState = ReturnType<typeof createState>;
