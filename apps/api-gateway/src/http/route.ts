import type { Request } from 'express';

/** The path template from the contract, never the URL, because paths can carry tokens. */
export const contractRoute = (req: Request) =>
  (req as { openapi?: { openApiRoute?: string } }).openapi?.openApiRoute ??
  // A rate-limited request stops before the validator; its registered path is a template too.
  (req.route as { path?: string } | undefined)?.path?.replace(/:(\w+)/g, '{$1}') ??
  'unmatched';
