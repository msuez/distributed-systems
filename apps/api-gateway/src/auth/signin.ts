import type { RequestHandler } from 'express';
import type { Dependencies } from '../app.ts';
import { isoTime } from '../http/timestamp.ts';

export const signin =
  ({ rpc }: Dependencies): RequestHandler =>
  async (req, res) => {
    const { email, password } = req.body;
    const token = await rpc.rpcRequest('auth:signin', { email, password });
    res.set('Cache-Control', 'no-store').json({
      accessToken: token.accessToken,
      tokenType: 'Bearer',
      expiresAt: isoTime(token.expiresAt),
    });
  };
