import { recoveryEmail } from '../domain/recovery.ts';
import { type NotifyDependencies, notify } from './notify.ts';

/** Sends the link of one command, once, and only while its token still works. */
export const sendRecovery =
  (dependencies: NotifyDependencies & { webUrl: string }) =>
  async (
    request: { messageId: string; userId: string; token: string; expiresAt: Date },
    signal: AbortSignal,
  ) => {
    const { messageId, userId, token, expiresAt } = request;
    if (expiresAt.getTime() <= Date.now()) return 'expired';
    return notify(
      dependencies,
      {
        id: messageId,
        userId,
        kind: 'recovery',
        email: (name) => recoveryEmail(name, dependencies.webUrl, token),
      },
      signal,
    );
  };
