import { timestampDate } from '@bufbuild/protobuf/wkt';
import type { Handlers, Logger } from '@ds/messaging';
import type { sendRecovery } from '../application/send-recovery.ts';

/** No retry can fix it, so it ends in the dead queue. Never put the command's fields in it. */
class InvalidCommand extends Error {
  override name = 'InvalidCommand';
}

export const commandHandlers = (
  recovery: ReturnType<typeof sendRecovery>,
  logger: Logger,
): Pick<Handlers<'notification'>, 'notification:send-recovery'> => ({
  'notification:send-recovery': async (
    { userId, rescueToken, expiresAt },
    { messageId, signal },
  ) => {
    if (!rescueToken || !expiresAt) throw new InvalidCommand('no token or no expiry');
    const request = { messageId, userId, token: rescueToken, expiresAt: timestampDate(expiresAt) };
    const outcome = await recovery(request, signal);
    if (outcome !== 'sent') {
      logger.info({ messageId, userId, outcome }, 'no recovery email');
    }
  },
});
