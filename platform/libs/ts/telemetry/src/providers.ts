// One provider per signal that has somewhere to go. Export is batched and bounded.
import { context, logs, metrics, propagation, trace } from '@opentelemetry/api';
import { AsyncLocalStorageContextManager } from '@opentelemetry/context-async-hooks';
import { W3CTraceContextPropagator } from '@opentelemetry/core';
import { OTLPLogExporter } from '@opentelemetry/exporter-logs-otlp-proto';
import { OTLPMetricExporter } from '@opentelemetry/exporter-metrics-otlp-proto';
import { OTLPTraceExporter } from '@opentelemetry/exporter-trace-otlp-proto';
import type { Resource } from '@opentelemetry/resources';
import { BatchLogRecordProcessor, LoggerProvider } from '@opentelemetry/sdk-logs';
import { MeterProvider, PeriodicExportingMetricReader } from '@opentelemetry/sdk-metrics';
import { BatchSpanProcessor, type Sampler, TracerProvider } from '@opentelemetry/sdk-trace';
import { scrubbing } from './exporter.ts';
import { type FinishedSpan, observer } from './processor.ts';

/** How long one export may take, so that a silent receiver cannot hold the process. */
const exporting = { timeoutMillis: 1500 };

/** The standard variables of the SDK, which its parts no longer read on their own. */
const milliseconds = (name: string, fallback: number) => Number(process.env[name]) || fallback;

export function enableContext() {
  context.setGlobalContextManager(new AsyncLocalStorageContextManager().enable());
  propagation.setGlobalPropagator(new W3CTraceContextPropagator());
}

export function enableTraces(
  resource: Resource,
  sampler: Sampler,
  spanEnded?: (span: FinishedSpan) => void,
) {
  const exporter = scrubbing(new OTLPTraceExporter(exporting));
  const provider = new TracerProvider({
    resource,
    sampler,
    spanProcessors: [
      new BatchSpanProcessor({
        exporter,
        scheduledDelayMillis: milliseconds('OTEL_BSP_SCHEDULE_DELAY', 5000),
      }),
      ...(spanEnded ? [observer(spanEnded)] : []),
    ],
  });
  trace.setGlobalTracerProvider(provider);
  return provider;
}

export function enableMetrics(resource: Resource) {
  const exporter = new OTLPMetricExporter(exporting);
  const reader = new PeriodicExportingMetricReader({
    exporter,
    exportIntervalMillis: milliseconds('OTEL_METRIC_EXPORT_INTERVAL', 10_000),
  });
  const provider = new MeterProvider({ resource, readers: [reader] });
  metrics.setGlobalMeterProvider(provider);
  return provider;
}

export function enableLogs(resource: Resource) {
  const exporter = new OTLPLogExporter(exporting);
  const provider = new LoggerProvider({
    resource,
    processors: [
      new BatchLogRecordProcessor({
        exporter,
        scheduledDelayMillis: milliseconds('OTEL_BLRP_SCHEDULE_DELAY', 1000),
      }),
    ],
  });
  logs.setGlobalLoggerProvider(provider);
  return provider;
}

export function disableGlobals() {
  for (const api of [trace, metrics, logs, context, propagation]) api.disable();
}
