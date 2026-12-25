import type { Attributes, Context, Link, SpanKind } from '@opentelemetry/api';
import {
  defaultResource,
  detectResources,
  envDetector,
  resourceFromAttributes,
} from '@opentelemetry/resources';
import {
  AlwaysOnSampler,
  ParentBasedSampler,
  type Sampler,
  SamplingDecision,
} from '@opentelemetry/sdk-trace';
import { setLogExport } from './logs.ts';
import type { FinishedSpan } from './processor.ts';
import {
  disableGlobals,
  enableContext,
  enableLogs,
  enableMetrics,
  enableTraces,
} from './providers.ts';

const SHUTDOWN_MS = 2000;

export interface StartOptions {
  /** Requests to leave out, judged by the attributes their span starts with. */
  ignore?: (attributes: Attributes) => boolean;
  /** Sees each finished span, to derive what no library records. */
  spanEnded?: (span: FinishedSpan) => void;
}

/** Flushes what is pending. Bounded, and never rejects. */
export type Shutdown = () => Promise<void>;

const samplerFor = (ignore: StartOptions['ignore']): Sampler => {
  const parentBased = new ParentBasedSampler({ root: new AlwaysOnSampler() });
  return {
    shouldSample(
      context: Context,
      traceId: string,
      name: string,
      kind: SpanKind,
      attributes: Attributes,
      links: Link[],
    ) {
      if (ignore?.(attributes)) return { decision: SamplingDecision.NOT_RECORD };
      return parentBased.shouldSample(context, traceId, name, kind, attributes, links);
    },
    toString: () => 'parent-based, always on',
  };
};

const resourceOf = (name: string) =>
  defaultResource()
    .merge(resourceFromAttributes({ 'service.name': name, 'deployment.environment.name': 'local' }))
    // OTEL_SERVICE_NAME and OTEL_RESOURCE_ATTRIBUTES win.
    .merge(detectResources({ detectors: [envDetector] }));

/**
 * Turns on each signal that has an OTLP endpoint in the standard environment variables. With none,
 * it does nothing and every OpenTelemetry call stays a no-op.
 */
export function start(serviceName: string, { ignore, spanEnded }: StartOptions = {}): Shutdown {
  const set = (signal: string) =>
    Boolean(
      process.env[`OTEL_EXPORTER_OTLP_${signal}_ENDPOINT`] ||
        process.env.OTEL_EXPORTER_OTLP_ENDPOINT,
    );
  const [traces, metrics, logs] = [set('TRACES'), set('METRICS'), set('LOGS')];
  if (!traces && !metrics && !logs) return async () => {};

  const resource = resourceOf(serviceName);
  enableContext();
  const providers = [
    traces && enableTraces(resource, samplerFor(ignore), spanEnded),
    metrics && enableMetrics(resource),
    logs && enableLogs(resource),
  ].filter((provider) => provider !== false);
  setLogExport(logs);

  return async () => {
    let timer: NodeJS.Timeout | undefined;
    const expired = new Promise<void>((resolve) => {
      timer = setTimeout(resolve, SHUTDOWN_MS);
    });
    const flushed = Promise.allSettled(providers.map((provider) => provider.shutdown()));
    await Promise.race([flushed, expired]);
    clearTimeout(timer);
    setLogExport(false);
    disableGlobals();
  };
}
