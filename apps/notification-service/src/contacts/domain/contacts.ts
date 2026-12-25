export interface Contact {
  userId: string;
  name: string;
  email: string;
}

export interface Contacts {
  /** Changes nothing when the user already has a contact, or had one deleted. */
  add(contact: Contact): Promise<'created' | 'exists' | 'deleted'>;
  /** Clears personal data and keeps the user from getting a contact later. */
  erase(userId: string): Promise<void>;
}
