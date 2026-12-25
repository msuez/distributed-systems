import { describe, expect, it } from 'vitest';
import { smtpEmulator } from './smtp-emulator.ts';

const email = {
  messageId: '01a2aebc-7400-7cc1-b02d-6165c481eb68',
  to: 'alice.smith@example.com',
  subject: 'Welcome',
  text: 'Hello',
};

async function sent(change: Partial<typeof email> = {}) {
  const written: string[] = [];
  await smtpEmulator((line) => written.push(line)).send({ ...email, ...change });
  return written.join('');
}

describe('the SMTP emulator', () => {
  it('writes one JSON line with the recipient masked and a Message-ID from the id', async () => {
    const output = await sent();
    expect(output.endsWith('\n')).toBe(true);
    expect(JSON.parse(output)).toEqual({
      channel: 'smtp-emulator',
      messageId: `<${email.messageId}@notification-service>`,
      to: 'a***@example.com',
      subject: 'Welcome',
      text: 'Hello',
    });
  });

  it('keeps quotes, newlines and HTML inside its one line', async () => {
    const text = 'Hello "Eve"\r\n{"channel":"smtp-emulator"}\n<script>x</script>\u2028end';
    const output = await sent({ text });
    expect(output.trimEnd().split(/[\r\n\u2028\u2029]/)).toHaveLength(1);
    expect(JSON.parse(output).text).toBe(text);
  });

  it('masks the address when the text repeats it, as a name made of it would', async () => {
    const output = await sent({ text: 'Hello ALICE.smith@example.com,' });
    expect(output.toLowerCase()).not.toContain('alice.smith');
  });
});
