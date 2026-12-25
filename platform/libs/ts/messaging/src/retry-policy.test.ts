import { describe, expect, it } from 'vitest';
import { isMessageId, nextStep } from './retry-policy.ts';

const delays = [1000, 5000, 30_000] as const;

describe('nextStep', () => {
  it.each([
    [undefined, '.retry.1s', '1', 1000],
    ['1', '.retry.5s', '2', 5000],
    ['2', '.retry.30s', '3', 30_000],
  ])('after x-attempt %s goes to %s', (header, suffix, attempt, delay) => {
    const at = (random: number) => nextStep(header, delays, () => random);
    expect(at(0)).toEqual({ suffix, attempt, expiration: String(delay * 0.8) });
    expect(at(0.5).expiration).toBe(String(delay));
    expect(at(1).expiration).toBe(String(delay * 1.2));
  });

  it('parks the message after the third retry, keeping its count', () => {
    expect(nextStep('3', delays)).toEqual({ suffix: '.dead', attempt: '3' });
  });

  it('keeps a message that must not be given up going round the last retry queue', () => {
    const forever = (header: string | undefined) => nextStep(header, delays, () => 0.5, true);
    expect(forever('2')).toEqual({ suffix: '.retry.30s', attempt: '3', expiration: '30000' });
    expect(forever('3')).toEqual({ suffix: '.retry.30s', attempt: '3', expiration: '30000' });
    expect(forever(undefined).suffix).toBe('.retry.1s');
  });

  it('treats a header it cannot read as a first delivery', () => {
    expect(nextStep('many', delays).attempt).toBe('1');
  });
});

describe('isMessageId', () => {
  it('accepts only a UUIDv7', () => {
    expect(isMessageId('0199a1b2-0000-7000-8000-000000000001')).toBe(true);
    expect(isMessageId('0199A1B2-0000-7000-B000-000000000001')).toBe(true);
    expect(isMessageId('0199a1b2-0000-4000-8000-000000000001')).toBe(false);
    expect(isMessageId('one')).toBe(false);
    expect(isMessageId(undefined)).toBe(false);
  });
});
