import { Router } from 'express';
import { type AugmentedRequest, rateLimit } from 'express-rate-limit';
import { httpError } from './problem.ts';

export interface RateLimits {
  signin: number;
  signup: number;
  recovery: number;
  reset: number;
  /** Reads of users, all together. The page that waits for a sign-up asks about once a second. */
  reads: number;
  /** Everything a client asks for, together, so that no path is free of limits. */
  total: number;
}

const windowMs = 60_000;

// Counts live in this process, so the real limit is this one multiplied by the replica count.
// The default key is the client IP, with IPv6 addresses grouped by subnet.
const perMinute = (limit: number) =>
  rateLimit({
    windowMs,
    limit,
    standardHeaders: false,
    legacyHeaders: false,
    handler: (req, res, next) => {
      const resetAt = (req as AugmentedRequest).rateLimit?.resetTime?.getTime();
      const waitMs = resetAt ? resetAt - Date.now() : windowMs;
      res.set('Retry-After', String(Math.max(1, Math.ceil(waitMs / 1_000))));
      next(httpError(429));
    },
  });

/** Mounted ahead of body parsing and validation, so refused requests cost as little as possible. */
export const rateLimits = ({
  signin = 10,
  signup = 30,
  recovery = 5,
  reset = 10,
  reads = 300,
  total = 600,
}: Partial<RateLimits> = {}) => {
  const read = perMinute(reads);
  const everything = perMinute(total);
  const routes = Router()
    .post('/auth/signin', perMinute(signin))
    .post('/auth/signup', perMinute(signup))
    .post('/auth/recovery', perMinute(recovery))
    .post('/auth/recovery/:rescue_token', perMinute(reset))
    .get('/users', read)
    .get('/users/:id', read);
  return { everything, routes };
};
