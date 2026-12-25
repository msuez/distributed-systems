import type { Mailer } from '../application/ports.ts';

const toStdout = (line: string) => {
  process.stdout.write(line);
};

const masked = (address: string) =>
  `${address.slice(0, 1)}***${address.slice(address.indexOf('@'))}`;

/**
 * Stands in for an SMTP server: one JSON line per email, written past the logger. Addresses never
 * reach logs, so the recipient is masked, also where the text repeats it.
 */
export const smtpEmulator = (write: (line: string) => void = toStdout): Mailer => ({
  async send({ messageId, to, subject, text }) {
    const address = new RegExp(to.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'), 'gi');
    const line = JSON.stringify({
      channel: 'smtp-emulator',
      // The same for every attempt, so that a repeated email can be told apart from a new one.
      messageId: `<${messageId}@notification-service>`,
      to: masked(to),
      subject,
      text: text.replace(address, () => masked(to)),
    });
    // JSON leaves these two as they are, and some readers break lines at them.
    write(`${line.replaceAll('\u2028', '\\u2028').replaceAll('\u2029', '\\u2029')}\n`);
  },
});
