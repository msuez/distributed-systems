import { describe, expect, it } from 'vitest';
import { canNeverExist } from './email.ts';

describe('canNeverExist', () => {
  it.each(['a@invalid', 'a@x.invalid', 'a@X.InVaLiD', 'a@x.invalid.', 'a@b@x.invalid'])(
    'is true for %s',
    (email) => expect(canNeverExist(email)).toBe(true),
  );
  it.each(['a@example.com', 'a@invalid.com', 'invalid@example.com', 'a@notinvalid'])(
    'is false for %s',
    (email) => expect(canNeverExist(email)).toBe(false),
  );
});
