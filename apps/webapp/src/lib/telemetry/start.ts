import { start } from '@ds/telemetry';
import { recordRequest } from './request-duration';

/** Probes and static files say nothing about the app. */
const ignored = /^\/(healthz|icon\.svg|_next\/)/;

export function startTelemetry() {
  // Next's own span for a fetch carries the whole URL: `tracedFetch` makes it by route instead.
  process.env.NEXT_OTEL_FETCH_DISABLED = '1';
  const shutdown = start('webapp', {
    ignore: (attributes) => ignored.test(String(attributes['http.target'] ?? '')),
    spanEnded: recordRequest,
  });
  // Next closes its server and exits on these signals: what is pending gets the time that takes.
  for (const signal of ['SIGTERM', 'SIGINT']) process.once(signal, shutdown);
}
