import { createServer } from 'node:http';
import type { AddressInfo } from 'node:net';
import { metrics, trace } from '@opentelemetry/api';
import { afterEach, expect, it, vi } from 'vitest';
import { logDestination, start } from './index.ts';
import { startReceiver } from './testing/receiver.ts';

afterEach(() => vi.unstubAllEnvs());

const stubAll = (env: Record<string, string>) => {
  for (const [name, value] of Object.entries(env)) vi.stubEnv(name, value);
};
const sink = () => {
  const lines: string[] = [];
  return { lines, write: (line: string) => void lines.push(line) };
};

it('does nothing when no OTLP endpoint is set', async () => {
  stubAll({ OTEL_EXPORTER_OTLP_ENDPOINT: '', OTEL_EXPORTER_OTLP_LOGS_ENDPOINT: '' });
  const shutdown = start('test-service');
  const span = trace.getTracer('test').startSpan('work');
  expect(span.isRecording()).toBe(false);
  const stdout = sink();
  expect(logDestination(stdout)).toBe(stdout);
  await expect(shutdown()).resolves.toBeUndefined();
});

it('exports traces, metrics and logs, and leaves the written lines as they were', async () => {
  const receiver = await startReceiver();
  stubAll(receiver.env);
  const shutdown = start('test-service');
  const stdout = sink();
  const logs = logDestination(stdout);
  const line = '{"level":40,"time":1,"service":"test-service","msg":"careful","count":2}\n';
  const traceId = trace.getTracer('test').startActiveSpan('work', (span) => {
    logs.write(line);
    span.end();
    return span.spanContext().traceId;
  });
  metrics.getMeter('test').createCounter('test.count').add(1);
  await shutdown();

  expect(stdout.lines).toEqual([line]);
  expect(receiver.spans()).toEqual([expect.objectContaining({ name: 'work', traceId })]);
  expect(receiver.spans()[0]?.resource).toMatchObject({
    'service.name': 'test-service',
    'deployment.environment.name': 'local',
  });
  expect(receiver.logs()).toEqual([
    expect.objectContaining({ body: 'careful', traceId, attributes: expect.anything() }),
  ]);
  expect(receiver.logs()[0]?.attributes).toMatchObject({ count: 2 });
  expect(receiver.bodies('/v1/metrics').join()).toContain('test.count');
  await receiver.close();
});

it('gives up on a silent receiver within two seconds, without failing', async () => {
  const server = createServer(() => {});
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  const url = `http://127.0.0.1:${(server.address() as AddressInfo).port}`;
  stubAll({ OTEL_EXPORTER_OTLP_ENDPOINT: url });
  const shutdown = start('test-service');
  trace.getTracer('test').startSpan('work').end();
  const before = Date.now();
  await expect(shutdown()).resolves.toBeUndefined();
  expect(Date.now() - before).toBeLessThan(2500);
  server.closeAllConnections();
  server.close();
});
