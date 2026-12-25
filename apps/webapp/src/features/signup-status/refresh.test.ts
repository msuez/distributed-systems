import { describe, expect, it } from 'vitest';
import { isExhausted, refreshCount } from './refresh';

describe('refresh without JavaScript', () => {
  it('reads the count from the address and ignores anything else', () => {
    expect(refreshCount('3')).toBe(3);
    expect(refreshCount('999')).toBe(18);
    for (const param of [undefined, '-1', '1.5', 'x', ['1', '2']]) {
      expect(refreshCount(param)).toBe(0);
    }
  });

  it('stops after about 90 seconds', () => {
    expect(isExhausted(17)).toBe(false);
    expect(isExhausted(18)).toBe(true);
  });
});
