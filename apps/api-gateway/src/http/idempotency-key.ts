import { randomUUID } from 'node:crypto';
import type { Request } from 'express';

/** Without a client key, a new one still protects the gateway's own retries. */
export const idempotencyKey = (req: Pick<Request, 'get'>) =>
  req.get('Idempotency-Key') ?? randomUUID();
