import { describe, expect, it } from 'vitest';
import { viewOf } from './views';

describe('signup views', () => {
  it('shows a final answer even after giving up', () => {
    expect(viewOf({ state: 'active' }, true)).toBe('ready');
    expect(viewOf({ state: 'rejected' }, true)).toBe('rejected');
    expect(viewOf({ state: 'unknown' }, false)).toBe('unknown');
  });

  it('keeps waiting through an unavailable gateway until the time is up', () => {
    expect(viewOf({ state: 'unavailable' }, false)).toBe('waiting');
    expect(viewOf({ state: 'pending' }, true)).toBe('delayed');
  });
});
