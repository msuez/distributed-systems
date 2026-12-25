import type { Request, RequestHandler } from 'express';
import type { Logger } from 'pino';

/** The path template from the contract, never the URL, because paths can carry tokens. */
const contractRoute = (req: Request) =>
  (req as { openapi?: { openApiRoute?: string } }).openapi?.openApiRoute ??
  // A rate-limited request stops before the validator; its registered path is a template too.
  (req.route as { path?: string } | undefined)?.path ??
  'unmatched';

export const requestLog =
  (logger: Logger): RequestHandler =>
  (req, res, next) => {
    const start = performance.now();
    res.on('finish', () => {
      const durationMs = Math.round(performance.now() - start);
      logger.info(
        { method: req.method, route: contractRoute(req), status: res.statusCode, durationMs },
        'request',
      );
    });
    next();
  };
