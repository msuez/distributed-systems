import express from 'express';

/** Only health checks: this service is driven by its commands. */
export function createApp(ping: () => Promise<unknown>) {
  const app = express().disable('x-powered-by');
  app.get('/healthz', (_req, res) => {
    res.sendStatus(200);
  });
  app.get('/readyz', async (_req, res) => {
    try {
      await ping();
      res.sendStatus(200);
    } catch {
      res.sendStatus(503);
    }
  });
  return app;
}
