// The server span and duration of each request, named by route template and never by path.

import { instruments, SECONDS } from '@ds/telemetry/instruments';
import {
  context,
  propagation,
  ROOT_CONTEXT,
  SpanKind,
  SpanStatusCode,
  trace,
} from '@opentelemetry/api';
import type { RequestHandler } from 'express';
import { contractRoute } from './route.ts';

const duration = instruments('api-gateway', (meter) =>
  meter.createHistogram('http.server.request.duration', SECONDS),
);
/** A caller can invent methods, and each would be a new series. */
const methods = new Set(['GET', 'HEAD', 'POST', 'PUT', 'PATCH', 'DELETE', 'OPTIONS']);

/** Continues the caller's trace. Mounted after health checks and Swagger, so those have none. */
export const traceRequests: RequestHandler = (req, res, next) => {
  const method = methods.has(req.method) ? req.method : '_OTHER';
  const caller = propagation.extract(ROOT_CONTEXT, req.headers);
  const span = trace.getTracer('api-gateway').startSpan(method, { kind: SpanKind.SERVER }, caller);
  const started = performance.now();
  res.once('close', () => {
    const route = contractRoute(req);
    const attributes = {
      'http.request.method': method,
      'http.response.status_code': res.statusCode,
      ...(route !== 'unmatched' && { 'http.route': route }),
    };
    if (route !== 'unmatched') span.updateName(`${method} ${route}`);
    span.setAttributes(attributes);
    if (res.statusCode >= 500) span.setStatus({ code: SpanStatusCode.ERROR });
    span.end();
    duration().record((performance.now() - started) / 1000, attributes);
  });
  context.with(trace.setSpan(caller, span), next);
};
