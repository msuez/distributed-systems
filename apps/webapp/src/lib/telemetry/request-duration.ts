// Next records no metrics, so the rate, errors and duration of a route come from its spans.
import type { FinishedSpan } from '@ds/telemetry';
import { instruments, SECONDS } from '@ds/telemetry/instruments';

const duration = instruments('webapp', (meter) =>
  meter.createHistogram('http.server.request.duration', SECONDS),
);

export function recordRequest({ attributes, duration: [seconds, nanos] }: FinishedSpan) {
  if (attributes['next.span_type'] !== 'BaseServer.handleRequest') return;
  const route = attributes['http.route'];
  // Without a route it is the proxy's pass over a request that is then served, and counted, again.
  if (typeof route !== 'string') return;
  duration().record(seconds + nanos / 1e9, {
    'http.request.method': String(attributes['http.method']),
    'http.response.status_code': Number(attributes['http.status_code']),
    'http.route': route,
  });
}
