import type { createRpc } from '@ds/rpc';
import express from 'express';
import type { Logger } from 'pino';
import { authRoutes } from './auth/routes.ts';
import { docs, validateRequests } from './http/contract.ts';
import { handleErrors, handleNotFound } from './http/errors.ts';
import { requestLog } from './http/request-log.ts';

export interface Dependencies {
  rpc: ReturnType<typeof createRpc>;
  logger: Logger;
}

export function createApp(dependencies: Dependencies) {
  const app = express().disable('x-powered-by');
  app.get(['/healthz', '/readyz'], (_req, res) => {
    res.sendStatus(200);
  });
  app.use('/docs', docs);
  app.use(requestLog(dependencies.logger));
  app.use(express.json({ limit: '16kb' }));
  app.use(validateRequests());
  app.use('/auth', authRoutes(dependencies));
  app.use(handleNotFound);
  app.use(handleErrors(dependencies.logger));
  return app;
}
