import { describe, expect, it } from 'vitest';
import { createOwnership } from './ownership.ts';

const held = (...partitions: number[]) => [{ topic: 't', partitions }];
const fetched = (partition: number, generation: number) => ({ topic: 't', partition, generation });

describe('ownership', () => {
  it('accepts what was fetched in any generation since a partition was gained', () => {
    const ownership = createOwnership();
    ownership.update(held(0, 1), 1);
    ownership.update(held(0), 2);
    expect(ownership.accepts(fetched(0, 1))).toBe(true);
    expect(ownership.accepts(fetched(0, 2))).toBe(true);
  });

  it('refuses what was fetched before a partition moved away, also once it is back', () => {
    const ownership = createOwnership();
    ownership.update(held(0, 1), 1);
    ownership.update(held(0), 2);
    expect(ownership.holds('t', 1)).toBe(false);
    expect(ownership.accepts(fetched(1, 1))).toBe(false);
    ownership.update(held(0, 1), 3);
    expect(ownership.accepts(fetched(1, 1))).toBe(false);
    expect(ownership.accepts(fetched(1, 3))).toBe(true);
  });
});
