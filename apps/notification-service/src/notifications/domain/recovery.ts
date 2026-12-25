export function recoveryEmail(name: string, webUrl: string, token: string) {
  const link = new URL('/settings/password', webUrl);
  link.searchParams.set('token', token);
  return {
    subject: 'Choose a new password',
    text:
      `Hello ${name},\n\nChoose a new password at ${link.href}\n\n` +
      'The link works once, for 15 minutes. If you did not ask for it, ignore this email: ' +
      'your password has not changed.\n',
  };
}
