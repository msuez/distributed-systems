import { readFileSync } from 'node:fs';
import { type RequestHandler, Router } from 'express';
import * as validator from 'express-openapi-validator';
import swaggerUi from 'swagger-ui-express';
import { parse } from 'yaml';

type Spec = Exclude<Parameters<typeof validator.middleware>[0]['apiSpec'], string>;

const file = new URL('../../../../platform/contracts/openapi/gateway.yaml', import.meta.url);
const spec: Spec = parse(readFileSync(process.env.OPENAPI_PATH ?? file, 'utf8'));

export const docs = Router().use(swaggerUi.serve, swaggerUi.setup(spec));

/** Rejects requests that do not match the published contract. */
export const validateRequests = (): RequestHandler[] =>
  validator.middleware({ apiSpec: spec, validateRequests: true, validateResponses: false });
