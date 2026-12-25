// The one way out for spans, so that no instrumentation can bypass the scrubbing.
import type { Attributes, AttributeValue } from '@opentelemetry/api';
import type { ReadableSpan, SpanExporter } from '@opentelemetry/sdk-trace';
import { scrub } from './scrub.ts';

/** Paths as a whole: the route template beside them says the same without any value. */
const dropped = new Set([
  'http.target',
  'url.path',
  'url.query',
  'exception.message',
  'exception.stacktrace',
]);

const clean = (value: AttributeValue | undefined) => {
  if (typeof value === 'string') return scrub(value);
  if (!Array.isArray(value)) return value;
  return value.map((item) => (typeof item === 'string' ? scrub(item) : item)) as AttributeValue;
};

const attributesOf = (attributes: Attributes = {}) =>
  Object.fromEntries(
    Object.entries(attributes)
      .filter(([key]) => !dropped.has(key))
      .map(([key, value]) => [key, clean(value)]),
  );

/** A view of the span: what it does not override, such as its context, stays the span's. */
const safe = (span: ReadableSpan): ReadableSpan =>
  Object.create(span, {
    name: { value: scrub(span.name) },
    attributes: { value: attributesOf(span.attributes) },
    // Messages are free text written by whoever failed: only the code of the status leaves.
    status: { value: { code: span.status.code } },
    events: {
      value: span.events.map((event) => ({
        ...event,
        name: scrub(event.name),
        attributes: attributesOf(event.attributes),
      })),
    },
    links: { value: span.links.map(({ context }) => ({ context })) },
  });

export const scrubbing = (exporter: SpanExporter): SpanExporter => ({
  export: (spans, done) => exporter.export(spans.map(safe), done),
  shutdown: () => exporter.shutdown(),
  forceFlush: async () => exporter.forceFlush?.(),
});
