import type { RequestHandler } from 'express';
import type { Dependencies } from '../app.ts';
import { isoTime } from '../http/timestamp.ts';

export const listUsers =
  ({ rpc }: Dependencies): RequestHandler =>
  async (req, res) => {
    // The contract validator has checked both, applied the default and turned limit into a number.
    const { limit, cursor = '' } = req.query as unknown as { limit: number; cursor?: string };
    const page = await rpc.rpcRequest('auth:list-users', { pageSize: limit, pageToken: cursor });
    res.json({
      users: page.users.map((user) => ({
        id: user.userId,
        name: user.name,
        createdAt: isoTime(user.createdAt),
      })),
      // Absent on the last page: JSON leaves out undefined fields.
      nextCursor: page.nextPageToken || undefined,
    });
  };
