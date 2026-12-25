import type { RequestHandler } from 'express';
import type { Dependencies } from '../app.ts';
import { statusName } from '../auth/user-status.ts';
import { isoTime } from '../http/timestamp.ts';

export const getUser =
  ({ rpc }: Dependencies): RequestHandler<{ id: string }> =>
  async (req, res) => {
    const { user } = await rpc.rpcRequest('auth:get-user', { userId: req.params.id });
    if (!user) throw new Error('response without a user');
    // Only active users have a name and a date. JSON leaves out undefined fields.
    res.json({
      id: user.userId,
      status: statusName(user.status),
      name: user.name || undefined,
      createdAt: user.createdAt && isoTime(user.createdAt),
    });
  };
