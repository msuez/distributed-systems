import { describe, expect, it } from 'vitest';
import { errorMessage } from './messages';

describe('errorMessage', () => {
  it('explains the codes a person can act on', () => {
    expect(errorMessage('already_exists')).toMatch(/already exists/);
    expect(errorMessage('service_unavailable')).toMatch(/unavailable/);
    expect(errorMessage('rate_limited')).toMatch(/Too many attempts/);
    expect(errorMessage('rate_limited', 30)).toMatch(/30 seconds/);
  });

  it('keeps sign-in failures generic', () => {
    expect(errorMessage('unauthenticated')).toBe('Incorrect email or password.');
  });

  it('has a fallback', () => {
    expect(errorMessage('not_found')).toMatch(/Something went wrong/);
  });
});
