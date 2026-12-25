import { describe, expect, it } from 'vitest';
import { sendWelcome } from './send-welcome.ts';

describe('the welcome email', () => {
  it('is not sent by an attempt that ran out of time, since its retry sends it', async () => {
    const attempt = new AbortController();
    const sent: string[] = [];
    const welcome = sendWelcome({
      notifications: { exists: async () => false, record: async () => {} },
      contacts: {
        async find() {
          attempt.abort();
          return { name: 'Ada', email: 'ada@example.com' };
        },
      },
      mailer: {
        async send({ messageId }) {
          sent.push(messageId);
        },
      },
      webUrl: 'http://localhost:3000',
    });
    await expect(welcome({ messageId: 'm', userId: 'u' }, attempt.signal)).rejects.toThrow();
    expect(sent).toEqual([]);
  });
});
