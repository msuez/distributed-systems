import type { Handlers, Logger } from '@ds/events';
import type { sendWelcome } from '../application/send-welcome.ts';

export const eventHandlers = (
  welcome: ReturnType<typeof sendWelcome>,
  logger: Logger,
): Handlers => ({
  'identity.user.registered.v1': async ({ userId }, { messageId, signal }) => {
    if ((await welcome({ messageId, userId }, signal)) === 'no-contact') {
      logger.info({ messageId, userId }, 'no welcome email: no contact');
    }
  },
});
