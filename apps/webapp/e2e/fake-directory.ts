// GET /users of the fake gateway. The cursor is opaque to the app.
import type { FakeState } from './fake-state.ts';

export type FakeListedUser = { id: string; name: string; createdAt: string };

const PAGE_SIZE = 20;
const encode = (offset: number) => Buffer.from(`offset:${offset}`).toString('base64url');

export const listUsers = (state: FakeState, query: URLSearchParams): [number, object] => {
  const cursor = query.get('cursor');
  const decoded = Buffer.from(cursor ?? encode(0), 'base64url').toString();
  const offset = /^offset:(\d+)$/.exec(decoded)?.[1];
  if (offset === undefined) return state.problem('invalid_request');
  const end = Number(offset) + PAGE_SIZE;
  const users = state.directory.slice(Number(offset), end);
  return [200, { users, ...(end < state.directory.length && { nextCursor: encode(end) }) }];
};
