export interface Contacts {
  /** Nothing for a user without a contact, or with a deleted one. */
  find(userId: string): Promise<{ name: string; email: string } | undefined>;
}

export interface Notifications {
  exists(messageId: string): Promise<boolean>;
  /** Recording one twice changes nothing. */
  record(notification: { id: string; userId: string; kind: 'welcome' | 'recovery' }): Promise<void>;
}

export interface Mailer {
  send(email: { messageId: string; to: string; subject: string; text: string }): Promise<void>;
}
