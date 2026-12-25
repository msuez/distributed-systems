import { describe, expect, it } from 'vitest';
import { restoredOrigin } from './same-origin';

const headers = (values: Record<string, string>) =>
  new Headers({ host: 'app.localhost:8090', ...values });

describe('restoredOrigin', () => {
  it('names the origin of a same-origin post that the referrer policy hid', () => {
    const post = headers({ origin: 'null', 'sec-fetch-site': 'same-origin' });
    expect(restoredOrigin(post)).toBe('http://app.localhost:8090');
  });

  it('prefers the host that a proxy forwarded', () => {
    const post = headers({
      origin: 'null',
      'sec-fetch-site': 'same-origin',
      'x-forwarded-host': 'example.com',
    });
    expect(restoredOrigin(post)).toBe('http://example.com');
  });

  it.each([
    { origin: 'null', 'sec-fetch-site': 'cross-site' },
    { origin: 'null', 'sec-fetch-site': 'same-site' },
    { origin: 'null' },
    { origin: 'http://evil.example', 'sec-fetch-site': 'same-origin' },
    { 'sec-fetch-site': 'same-origin' },
  ] as Record<string, string>[])('leaves %j alone', (values) => {
    expect(restoredOrigin(headers(values))).toBeUndefined();
  });
});
