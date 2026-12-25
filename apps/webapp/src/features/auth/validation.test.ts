import { describe, expect, it } from 'vitest';
import { validateSignin, validateSignup } from './validation';

const valid = { name: 'Ada', email: 'ada@example.com', password: 'x'.repeat(10) };

describe('validateSignup', () => {
  it('accepts the limits of the contract', () => {
    expect(validateSignup(valid)).toEqual({});
    expect(validateSignup({ ...valid, name: 'n'.repeat(80), password: 'p'.repeat(128) })).toEqual(
      {},
    );
  });

  it.each([
    ['name', ''],
    ['name', 'n'.repeat(81)],
    ['name', 'a\tb'],
    ['email', ''],
    ['email', 'ada'],
    ['email', `${'a'.repeat(250)}@b.co`],
    ['password', 'x'.repeat(9)],
    ['password', 'x'.repeat(129)],
  ])('flags %s = %j', (field, value) => {
    expect(Object.keys(validateSignup({ ...valid, [field]: value }))).toEqual([field]);
  });
});

describe('validateSignin', () => {
  it('only requires both fields, leaving credentials to the server', () => {
    expect(validateSignin({ email: 'a@b', password: 'short' })).toEqual({});
    expect(Object.keys(validateSignin({ email: '', password: '' }))).toEqual(['email', 'password']);
  });
});
