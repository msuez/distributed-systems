import { welcomeEmail } from '../domain/welcome.ts';
import { type NotifyDependencies, notify } from './notify.ts';

/** Sends the welcome email of one event, once. */
export const sendWelcome =
  (dependencies: NotifyDependencies & { webUrl: string }) =>
  ({ messageId, userId }: { messageId: string; userId: string }, signal: AbortSignal) =>
    notify(
      dependencies,
      {
        id: messageId,
        userId,
        kind: 'welcome',
        email: (name) => welcomeEmail(name, dependencies.webUrl),
      },
      signal,
    );
