import { welcomeEmail } from '../domain/welcome.ts';
import type { Contacts, Mailer, Notifications } from './ports.ts';

/**
 * Sends the welcome email of one event, once. A crash between sending and recording sends it again,
 * which is accepted: SMTP cannot join a transaction.
 */
export const sendWelcome =
  (dependencies: {
    contacts: Contacts;
    notifications: Notifications;
    mailer: Mailer;
    webUrl: string;
  }) =>
  async ({ messageId, userId }: { messageId: string; userId: string }, signal: AbortSignal) => {
    const { contacts, notifications, mailer, webUrl } = dependencies;
    if (await notifications.exists(messageId)) return 'already-sent';
    const contact = await contacts.find(userId);
    if (!contact) return 'no-contact';
    // Out of time: the retry that follows sends it.
    signal.throwIfAborted();
    await mailer.send({ messageId, to: contact.email, ...welcomeEmail(contact.name, webUrl) });
    await notifications.record({ id: messageId, userId, kind: 'welcome' });
    return 'sent';
  };
