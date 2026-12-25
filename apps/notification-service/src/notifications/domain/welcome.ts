export function welcomeEmail(name: string, webUrl: string) {
  const signIn = new URL('/signin', webUrl).href;
  return {
    subject: 'Welcome',
    text: `Hello ${name},\n\nYour account is ready. Sign in at ${signIn}\n`,
  };
}
