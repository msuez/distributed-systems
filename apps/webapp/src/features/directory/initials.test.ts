import { describe, expect, it } from 'vitest';
import { initials } from './initials';

const pair = (first: string, last: string) => `${first}${last}`;

describe('initials', () => {
  it.each([
    ['Ada Lovelace', pair('A', 'L')],
    ['  grace   brewster   murray hopper ', pair('G', 'H')],
    ['Prince', 'P'],
    ['élodie durand', pair('É', 'D')],
    ['E\u0301mile', 'E\u0301'],
    ['𝒜da 𝔏ovelace', pair('𝒜', '𝔏')],
    ['👩🏽‍💻 Grace 🚀', 'G'],
    // Two emoji do not fit in an avatar, so letters win and an emoji stands alone.
    ['👩🏽‍💻 🚀', '👩🏽‍💻'],
    ['🇦🇷', '🇦🇷'],
    // A zero width non-joiner keeps two letters of a joining script from fusing.
    ['محمد علي', 'م\u200Cع'],
    ['李小龙', '李'],
    ['(Bob) "The Builder"', pair('B', 'B')],
    ['Ada - Lovelace -', pair('A', 'L')],
    ['???', '?'],
    ['', ''],
  ])('takes whole characters from %j', (name, expected) => {
    expect(initials(name)).toBe(expected);
  });
});
