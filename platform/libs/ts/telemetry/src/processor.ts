import type { ReadableSpan, SpanProcessor } from '@opentelemetry/sdk-trace';

export type FinishedSpan = ReadableSpan;

export const observer = (ended: (span: ReadableSpan) => void): SpanProcessor => ({
  onStart: () => {},
  onEnd: ended,
  forceFlush: async () => {},
  shutdown: async () => {},
});
