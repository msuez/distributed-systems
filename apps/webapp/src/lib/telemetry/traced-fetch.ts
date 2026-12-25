// The client span and duration of a call to the gateway, named by route and never by URL.
import { instruments, SECONDS } from '@ds/telemetry/instruments';
import { templatePath } from '@ds/telemetry/scrub';
import { context, propagation, SpanKind, SpanStatusCode, trace } from '@opentelemetry/api';

const duration = instruments('webapp', (meter) =>
  meter.createHistogram('http.client.request.duration', SECONDS),
);

export function tracedFetch(base: string, path: string, init: RequestInit): Promise<Response> {
  const method = init.method ?? 'GET';
  const route = templatePath(path);
  const attributes = { 'http.request.method': method, 'http.route': route };
  const options = { kind: SpanKind.CLIENT, attributes };
  const tracer = trace.getTracer('webapp');
  return tracer.startActiveSpan(`${method} ${route}`, options, async (span) => {
    const carried: Record<string, string> = {};
    propagation.inject(context.active(), carried);
    // Untouched when nothing traces.
    const headers = { ...(init.headers as Record<string, string>), ...carried };
    const request = Object.keys(carried).length > 0 ? { ...init, headers } : init;
    const started = performance.now();
    let status: number | undefined;
    try {
      const response = await fetch(`${base}${path}`, request);
      status = response.status;
      return response;
    } finally {
      const answered = status !== undefined && { 'http.response.status_code': status };
      if (answered) span.setAttributes(answered);
      if (status === undefined || status >= 500) span.setStatus({ code: SpanStatusCode.ERROR });
      span.end();
      const seconds = (performance.now() - started) / 1000;
      duration().record(seconds, { ...attributes, ...answered });
    }
  });
}
