import { expect, it } from 'vitest';
import { scrub } from './scrub.ts';

const token = 'Zq9_-aB3'.padEnd(43, 'k');
const jwt = 'eyJhbGciOiJFUzI1NiJ9.eyJzdWIiOiIxIn0.c2lnbmF0dXJl';

it.each([
  `/settings/password/${token}`,
  `/auth%2Frecovery%2F${token}`,
  `/AUTH/RECOVERY//${token}`,
  `next=%2Fsettings%3Ftoken%3D${token}`,
  `bare ${token} token`,
  `bad token ${jwt}.`,
  `{ password: '${token.slice(0, 20)}' }`,
  `{"newPassword":"${token.slice(0, 20)} x"}`,
  `password=${token.slice(0, 20)}`,
])('hides the secret in %s', (text) => {
  const scrubbed = scrub(text);
  expect(scrubbed).not.toContain(token.slice(0, 20));
  expect(scrubbed).not.toContain('eyJzdWIi');
});

it.each([
  'service started',
  'user 0198a2b4-7c1e-7000-8000-000000000001 active',
  'SELECT id WHERE a = ?',
])('keeps %s', (text) => expect(scrub(text)).toBe(text));

it.each(['a@', 'a%40', 'x', '/', 'eyJ', 'http://', 'token', 'password: '])(
  'takes no time over a long run of %s',
  (piece) => {
    const before = performance.now();
    scrub(piece.repeat(100_000));
    expect(performance.now() - before).toBeLessThan(150);
  },
);

it('shortens a long text without leaving half an address', () => {
  const scrubbed = scrub(`${'word '.repeat(818)}ada.lovelace@example.com`);
  expect(scrubbed).not.toContain('ada');
  expect(scrubbed.length).toBeGreaterThan(4000);
});
