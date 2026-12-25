import type { RequestHandler } from 'express';
import type { Dependencies } from '../app.ts';
import { idempotencyKey } from '../http/idempotency-key.ts';

export const requestRecovery =
  ({ rpc }: Dependencies): RequestHandler =>
  async (req, res) => {
    const { email } = req.body;
    const { replayed } = await rpc.rpcRequest(
      'auth:request-recovery',
      { email },
      { idempotencyKey: idempotencyKey(req) },
    );
    if (replayed) res.set('Idempotency-Replayed', 'true');
    res.status(202).end();
  };

export const resetPassword =
  ({ rpc }: Dependencies): RequestHandler<{ rescue_token: string }> =>
  async (req, res) => {
    const { replayed } = await rpc.rpcRequest(
      'auth:reset-password',
      { rescueToken: req.params.rescue_token, newPassword: req.body.password },
      { idempotencyKey: idempotencyKey(req) },
    );
    if (replayed) res.set('Idempotency-Replayed', 'true');
    res.status(204).end();
  };
