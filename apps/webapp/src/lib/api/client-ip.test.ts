import { describe, expect, it } from 'vitest';
import { forwardedHeaders } from './client-ip';

describe('forwardedHeaders', () => {
  it('forwards only the entry the ingress appended', () => {
    expect(forwardedHeaders('6.6.6.6, 10.0.0.1,203.0.113.7 ')).toEqual({
      'X-Forwarded-For': '203.0.113.7',
    });
  });

  it.each([null, '', ' ', '1.1.1.1, '])('sends nothing for %j', (incoming) => {
    expect(forwardedHeaders(incoming)).toEqual({});
  });
});
