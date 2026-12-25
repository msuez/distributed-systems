import type { RequestHandler } from 'express';
import type { Dependencies } from '../app.ts';
import { statusName } from '../auth/user-status.ts';
import type { Session } from '../auth/verify-token.ts';
import { isoTime } from '../http/timestamp.ts';

export const me =
  ({ rpc }: Dependencies): RequestHandler =>
  async (_req, res) => {
    const session: Session = res.locals.session;
    const user = await rpc.rpcRequest('auth:get-profile', session);
    res.set('Cache-Control', 'no-store').json({
      id: user.userId,
      name: user.name,
      email: user.email,
      status: statusName(user.status),
      createdAt: isoTime(user.createdAt),
    });
  };
