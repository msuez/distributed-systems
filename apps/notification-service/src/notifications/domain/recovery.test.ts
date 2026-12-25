import { describe, expect, it } from 'vitest';
import { recoveryEmail } from './recovery.ts';

const linkIn = (text: string) => new URL(text.match(/http\S+/)?.[0] ?? 'http://no-link');

describe('recoveryEmail', () => {
  it('greets by name and links to the page that sets a new password', () => {
    const { subject, text } = recoveryEmail(
      'Ada Lovelace',
      'http://app.localhost:8090/',
      'tok-en_1',
    );
    expect(subject).toBe('Choose a new password');
    expect(text).toContain('Hello Ada Lovelace,');
    expect(text).toContain('http://app.localhost:8090/settings/password?token=tok-en_1');
  });

  it('encodes the token, so that none of it can change the link', () => {
    const token = 'a b&c=d#e?f%g';
    const link = linkIn(recoveryEmail('Ada', 'http://localhost:3000', token).text);
    expect([...link.searchParams]).toEqual([['token', token]]);
    expect(link.hash).toBe('');
  });

  it('says how long the link works, and what to do if it was not asked for', () => {
    const { text } = recoveryEmail('Ada', 'http://localhost:3000', 't');
    expect(text).toContain('works once, for 15 minutes');
    expect(text).toContain('If you did not ask for it, ignore this email');
  });
});
