import { describe, expect, it } from 'vitest';
import { readCursor, usersHref } from './cursor';

describe('readCursor', () => {
  it('is the first page without a cursor', () => {
    expect(readCursor(undefined)).toEqual({ valid: true });
  });

  it('accepts an opaque value of up to 128 characters', () => {
    const cursor = 'a'.repeat(128);
    expect(readCursor(cursor)).toEqual({ valid: true, cursor });
  });

  it.each([[''], ['a'.repeat(129)], [['a', 'b']], [['a']]])('rejects %j', (value) => {
    expect(readCursor(value)).toEqual({ valid: false });
  });
});

describe('usersHref', () => {
  it('links to the newest users without a cursor', () => {
    expect(usersHref()).toBe('/users');
  });

  it('encodes the cursor', () => {
    expect(usersHref('a+b/c=&d')).toBe('/users?cursor=a%2Bb%2Fc%3D%26d');
  });
});
