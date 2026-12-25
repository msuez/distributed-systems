import { context } from '@opentelemetry/api';
import type { RequestHandler } from 'express';
import type { Logger } from 'pino';
import { contractRoute } from './route.ts';

export const requestLog =
  (logger: Logger): RequestHandler =>
  (req, res, next) => {
    const start = performance.now();
    const log = () => {
      const durationMs = Math.round(performance.now() - start);
      logger.info(
        { method: req.method, route: contractRoute(req), status: res.statusCode, durationMs },
        'request',
      );
    };
    // The event fires outside the request's context: bound, the line keeps its trace.
    res.on('finish', context.bind(context.active(), log));
    next();
  };
