import type { Handlers } from '@ds/messaging';
import type { createContact } from '../application/create-contact.ts';
import type { deleteContact } from '../application/delete-contact.ts';

export const commandHandlers = (useCases: {
  create: ReturnType<typeof createContact>;
  erase: ReturnType<typeof deleteContact>;
}): Pick<
  Handlers<'notification'>,
  'notification:create-contact' | 'notification:delete-contact'
> => ({
  'notification:create-contact': ({ userId, name, email }, { messageId }) =>
    useCases.create({ messageId, userId, name, email }),
  'notification:delete-contact': ({ userId }, { messageId }) =>
    useCases.erase({ messageId, userId }),
});
