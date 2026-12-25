import { describe, expect, it } from 'vitest';
import { parseTheme, themeCookie } from './theme';

describe('theme', () => {
  it('is dark unless light was chosen', () => {
    expect([undefined, 'system', 'dark', 'light'].map(parseTheme)).toEqual([
      'dark',
      'dark',
      'dark',
      'light',
    ]);
  });

  it('persists for a year across the whole site', () => {
    expect(themeCookie('light')).toBe('theme=light; Path=/; Max-Age=31536000; SameSite=Lax');
  });
});
