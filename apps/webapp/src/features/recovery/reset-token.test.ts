import { describe, expect, it } from 'vitest';
import { parseResetToken } from './reset-token';

const token = 'Ab0_-'.padEnd(43, 'x');

describe('parseResetToken', () => {
  it('accepts 43 URL-safe characters', () => {
    expect(parseResetToken(token)).toBe(token);
  });

  it.each([
    undefined,
    '',
    token.slice(1),
    `${token}x`,
    `${token.slice(1)}/`,
    `${token.slice(1)}.`,
    `${token}\n`,
    [token, token],
  ])('rejects %j', (value) => {
    expect(parseResetToken(value)).toBeUndefined();
  });
});
