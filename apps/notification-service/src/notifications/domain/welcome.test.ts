import { describe, expect, it } from 'vitest';
import { welcomeEmail } from './welcome.ts';

describe('welcomeEmail', () => {
  it('greets by name and links to the sign-in page', () => {
    const { subject, text } = welcomeEmail('Ada Lovelace', 'http://app.localhost:8090');
    expect(subject).toBe('Welcome');
    expect(text).toContain('Hello Ada Lovelace,');
    expect(text).toContain('http://app.localhost:8090/signin');
  });

  it('builds the same link when the web URL ends in a slash', () => {
    expect(welcomeEmail('Ada', 'http://localhost:3000/').text).toContain(
      'http://localhost:3000/signin',
    );
  });
});
