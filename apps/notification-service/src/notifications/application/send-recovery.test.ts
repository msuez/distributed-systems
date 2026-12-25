import { describe, expect, it } from 'vitest';
import type { Mailer, Notifications } from './ports.ts';
import { sendRecovery } from './send-recovery.ts';

const signal = new AbortController().signal;
const request = (expiresInMs = 60_000) => ({
  messageId: 'm',
  userId: 'u',
  token: 'secret',
  expiresAt: new Date(Date.now() + expiresInMs),
});

function setup({ recorded = false, contact = true, onFind = () => {} } = {}) {
  const emails: Parameters<Mailer['send']>[0][] = [];
  const records: Parameters<Notifications['record']>[0][] = [];
  const recovery = sendRecovery({
    notifications: {
      exists: async () => recorded,
      record: async (notification) => void records.push(notification),
    },
    contacts: {
      async find() {
        onFind();
        return contact ? { name: 'Ada', email: 'ada@example.com' } : undefined;
      },
    },
    mailer: { send: async (email) => void emails.push(email) },
    webUrl: 'http://localhost:3000',
  });
  return { recovery, emails, records };
}

describe('the recovery email', () => {
  it('goes to the contact with the link, and is recorded', async () => {
    const { recovery, emails, records } = setup();
    expect(await recovery(request(), signal)).toBe('sent');
    expect(emails).toEqual([
      expect.objectContaining({
        messageId: 'm',
        to: 'ada@example.com',
        text: expect.stringContaining('http://localhost:3000/settings/password?token=secret'),
      }),
    ]);
    expect(records).toEqual([{ id: 'm', userId: 'u', kind: 'recovery' }]);
  });

  it.each([
    ['already-sent', { recorded: true }, request()],
    ['expired', {}, request(-1)],
    ['no-contact', { contact: false }, request()],
  ])('is skipped as %s', async (outcome, state, asked) => {
    const { recovery, emails, records } = setup(state);
    expect(await recovery(asked, signal)).toBe(outcome);
    expect([emails, records]).toEqual([[], []]);
  });

  it('is not sent by an attempt that ran out of time, since its retry sends it', async () => {
    const attempt = new AbortController();
    const { recovery, emails } = setup({ onFind: () => attempt.abort() });
    await expect(recovery(request(), attempt.signal)).rejects.toThrow();
    expect(emails).toEqual([]);
  });
});
