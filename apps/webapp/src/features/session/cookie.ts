export const SESSION_COOKIE = 'session';

export const sessionCookieOptions = (expiresAt: string, cookieSecure?: string) => ({
  httpOnly: true,
  sameSite: 'lax' as const,
  path: '/',
  secure: cookieSecure !== 'false',
  expires: new Date(expiresAt),
});
