import type { Contacts, Mailer, Notifications } from './ports.ts';

export interface NotifyDependencies {
  contacts: Contacts;
  notifications: Notifications;
  mailer: Mailer;
}

/**
 * Sends the email of one message, once. A crash between sending and recording sends it again,
 * which is accepted: SMTP cannot join a transaction.
 */
export const notify = async (
  { contacts, notifications, mailer }: NotifyDependencies,
  message: {
    id: string;
    userId: string;
    kind: Parameters<Notifications['record']>[0]['kind'];
    email: (name: string) => { subject: string; text: string };
  },
  signal: AbortSignal,
) => {
  const { id, userId, kind, email } = message;
  if (await notifications.exists(id)) return 'already-sent';
  const contact = await contacts.find(userId);
  if (!contact) return 'no-contact';
  // Out of time: the retry that follows sends it.
  signal.throwIfAborted();
  await mailer.send({ messageId: id, to: contact.email, ...email(contact.name) });
  await notifications.record({ id, userId, kind });
  return 'sent';
};
