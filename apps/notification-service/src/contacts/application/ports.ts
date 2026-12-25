import type { Contacts } from '../domain/contacts.ts';

export type RejectionReason = 'undeliverable-email' | 'contact-deleted';

/** What a create-contact command is answered with. Its id is the reply's message id. */
export type Reply = { id: string } & (
  | { key: 'auth:contact-created'; payload: { userId: string } }
  | { key: 'auth:contact-rejected'; payload: { userId: string; reason: RejectionReason } }
);

export interface Inbox {
  /** False when the message was processed before. Holds back concurrent deliveries of it. */
  claim(messageId: string): Promise<boolean>;
  record(messageId: string, reply: Reply): Promise<void>;
  replyTo(messageId: string): Promise<Reply | undefined>;
  /** Removes up to 1000 rows with an older message id, and says how many. */
  purgeBefore(messageId: string): Promise<number>;
}

export interface UnitOfWork {
  /** Commits everything `steps` did, or nothing. */
  run<T>(steps: (tx: { contacts: Contacts; inbox: Inbox }) => Promise<T>): Promise<T>;
}

export interface Replies {
  send(reply: Reply): Promise<void>;
}
