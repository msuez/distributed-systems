const graphemes = new Intl.Segmenter('en', { granularity: 'grapheme' });
// Skips punctuation and invisible marks, so "(Bob)" gives B.
const written = /[\p{L}\p{N}]/u;
const emoji = /[\p{Extended_Pictographic}\p{Regional_Indicator}]/u;
const joining = /[\p{Script=Arabic}\p{Script=Syriac}]/u;
// Keeps two letters of a joining script from fusing into one shape.
const NON_JOINER = '\u200C';

const segments = (text: string) => Array.from(graphemes.segment(text), ({ segment }) => segment);

// Graphemes, not code units: an emoji or an accented letter is never cut in half.
export const initials = (name: string): string => {
  const words = name.split(/\s+/);
  const letters = words
    .map((word) => segments(word).find((segment) => written.test(segment)))
    .filter((letter) => letter !== undefined);
  const [first, ...rest] = letters;
  if (first === undefined) {
    const all = segments(name.trim());
    return all.find((segment) => emoji.test(segment)) ?? all[0] ?? '';
  }
  const last = rest.at(-1);
  if (last === undefined) return first.toLocaleUpperCase('en-US');
  const separator = joining.test(first) && joining.test(last) ? NON_JOINER : '';
  return `${first}${separator}${last}`.toLocaleUpperCase('en-US');
};
