import { randomUUIDv7 } from 'node:crypto';
import type { Contact, Contacts } from '../domain/contacts.ts';
import { canNeverExist } from '../domain/email.ts';
import type { Replies, Reply, UnitOfWork } from './ports.ts';

async function replyFor(contacts: Contacts, contact: Contact): Promise<Reply> {
  const { userId } = contact;
  const id = randomUUIDv7();
  const rejected = (reason: 'undeliverable-email' | 'contact-deleted'): Reply => ({
    id,
    key: 'auth:contact-rejected',
    payload: { userId, reason },
  });
  if (canNeverExist(contact.email)) return rejected('undeliverable-email');
  if ((await contacts.add(contact)) === 'deleted') return rejected('contact-deleted');
  return { id, key: 'auth:contact-created', payload: { userId } };
}

/** Registers the contact once and answers every delivery of the command with the same reply. */
export const createContact =
  (work: UnitOfWork, replies: Replies) =>
  async ({ messageId, ...contact }: Contact & { messageId: string }) => {
    const reply = await work.run(async ({ contacts, inbox }) => {
      if (!(await inbox.claim(messageId))) return inbox.replyTo(messageId);
      const answer = await replyFor(contacts, contact);
      await inbox.record(messageId, answer);
      return answer;
    });
    // Only after the commit. If this fails, the redelivery finds the reply in the inbox.
    if (reply) await replies.send(reply);
  };
