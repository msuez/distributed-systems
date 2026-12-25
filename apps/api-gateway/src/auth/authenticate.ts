import type { RequestHandler } from 'express';
import type { JWTVerifyGetKey } from 'jose';
import { httpError } from '../http/problem.ts';
import { verifyToken } from './verify-token.ts';

const bearer = /^Bearer +([^\s]+)$/i;

const noKeys: JWTVerifyGetKey = () => {
  throw httpError(503, new Error('no key source configured'));
};

/** Puts the verified session in `res.locals.session`. */
export const authenticate =
  (keys: JWTVerifyGetKey = noKeys): RequestHandler =>
  async (req, res, next) => {
    const token = bearer.exec(req.get('Authorization') ?? '')?.[1];
    if (!token) throw httpError(401);
    res.locals.session = await verifyToken(token, keys);
    next();
  };
