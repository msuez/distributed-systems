import type { RequestHandler } from 'express';
import type { Dependencies } from '../app.ts';
import { idempotencyKey } from '../http/idempotency-key.ts';
import { statusName } from './user-status.ts';

export const signup =
  ({ rpc }: Dependencies): RequestHandler =>
  async (req, res) => {
    const { name, email, password } = req.body;
    const user = await rpc.rpcRequest(
      'auth:signup',
      { name, email, password },
      { idempotencyKey: idempotencyKey(req) },
    );
    if (user.replayed) res.set('Idempotency-Replayed', 'true');
    res.status(202).json({ id: user.userId, status: statusName(user.status) });
  };
