import type { UnitOfWork } from './ports.ts';

export const deleteContact =
  (work: UnitOfWork) =>
  ({ messageId, userId }: { messageId: string; userId: string }) =>
    work.run(async ({ contacts, inbox }) => {
      if (await inbox.claim(messageId)) await contacts.erase(userId);
    });
