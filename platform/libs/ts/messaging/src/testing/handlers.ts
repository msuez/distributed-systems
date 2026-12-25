import type { Handlers } from '../types.ts';

/** Every command of notification-service, doing nothing unless a test says otherwise. */
export const notificationHandlers = (
  overrides: Partial<Handlers<'notification'>> = {},
): Handlers<'notification'> => ({
  'notification:create-contact': async () => {},
  'notification:delete-contact': async () => {},
  'notification:send-recovery': async () => {},
  ...overrides,
});
