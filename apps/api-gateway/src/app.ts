import type { createRpc } from '@ds/rpc';
import express from 'express';
import type { JWTVerifyGetKey } from 'jose';
import type { Logger } from 'pino';
import { authRoutes } from './auth/routes.ts';
import { docs, validateRequests } from './http/contract.ts';
import { handleErrors, handleNotFound } from './http/errors.ts';
import { type RateLimits, rateLimits } from './http/rate-limit.ts';
import { requestLog } from './http/request-log.ts';
import { traceRequests } from './http/telemetry.ts';
import { userRoutes } from './users/routes.ts';

export interface Dependencies {
  rpc: ReturnType<typeof createRpc>;
  logger: Logger;
  /** auth-service's verification keys. Without them every bearer token answers 503. */
  jwks?: JWTVerifyGetKey;
  /** Requests per minute and client IP. */
  rateLimits?: Partial<RateLimits>;
}

export function createApp(dependencies: Dependencies) {
  const app = express().disable('x-powered-by');
  // One trusted hop (the Istio ingress, or the web app acting for its visitor) appends the client.
  app.set('trust proxy', 1);
  app.get(['/healthz', '/readyz'], (_req, res) => {
    res.sendStatus(200);
  });
  const limits = rateLimits(dependencies.rateLimits);
  app.use('/docs', limits.everything, docs);
  app.use(traceRequests);
  app.use(requestLog(dependencies.logger));
  app.use(limits.everything, limits.routes);
  app.use(express.json({ limit: '16kb' }));
  app.use(validateRequests());
  app.use('/auth', authRoutes(dependencies));
  app.use('/users', userRoutes(dependencies));
  app.use(handleNotFound);
  app.use(handleErrors(dependencies.logger));
  return app;
}
