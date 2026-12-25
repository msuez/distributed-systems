import { describe, expect, it } from 'vitest';
import { sessionCookieOptions } from './cookie';

const expiresAt = '2030-01-02T03:04:05.000Z';

describe('sessionCookieOptions', () => {
  it('is httpOnly, lax, site wide, secure and expires with the token', () => {
    expect(sessionCookieOptions(expiresAt)).toEqual({
      httpOnly: true,
      sameSite: 'lax',
      path: '/',
      secure: true,
      expires: new Date(expiresAt),
    });
  });

  it('drops Secure only for the literal "false"', () => {
    expect(sessionCookieOptions(expiresAt, 'false')).toMatchObject({ secure: false });
    expect(sessionCookieOptions(expiresAt, '0')).toMatchObject({ secure: true });
  });
});
