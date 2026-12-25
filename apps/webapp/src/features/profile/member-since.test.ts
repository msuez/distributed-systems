import { describe, expect, it } from 'vitest';
import { memberSince } from './member-since';

describe('memberSince', () => {
  it('formats the date in UTC so every server says the same', () => {
    expect(memberSince('2026-03-14T23:30:00-05:00')).toBe('March 15, 2026');
  });
});
