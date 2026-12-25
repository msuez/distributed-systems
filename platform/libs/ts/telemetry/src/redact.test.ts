import { SpanStatusCode, trace } from '@opentelemetry/api';
import { afterEach, expect, it, vi } from 'vitest';
import { logDestination, start, templatePath } from './index.ts';
import { startReceiver } from './testing/receiver.ts';

afterEach(() => vi.unstubAllEnvs());

const token = 'Zq9_-aB3'.padEnd(43, 'k');

it.each([
  [`/auth/recovery/${token}`, '/auth/recovery/{rescue_token}'],
  ['/auth/recovery/short', '/auth/recovery/{rescue_token}'],
  ['/auth/recovery', '/auth/recovery'],
  ['/users/me', '/users/me'],
  ['/users/ada%40example.com', '/users/{id}'],
  [`/settings/password/${token}`, '/settings/password/{id}'],
  [`/settings/password?token=${token}`, '/settings/password'],
])('templates %s', (path, template) => {
  expect(templatePath(path)).toBe(template);
});

it('lets no URL, query, exception message or address leave in a span', async () => {
  const receiver = await startReceiver();
  vi.stubEnv('OTEL_EXPORTER_OTLP_ENDPOINT', receiver.url);
  const shutdown = start('test-service');
  const url = `http://gateway:8080/auth/recovery/${token}?next=ada@example.com`;
  const span = trace.getTracer('test').startSpan(`fetch GET ${url}`, {
    attributes: {
      'http.target': `/settings/password?token=${token}`,
      'http.url': url,
      'url.path': `/auth/recovery/${token}`,
      'url.query': `token=${token}`,
      'next.span_name': `fetch POST ${url}`,
      'http.route': '/settings/password',
    },
  });
  span.recordException(new Error(`no route for ${url} of ada@example.com`));
  span.setStatus({ code: SpanStatusCode.ERROR, message: `failed: token=${token}` });
  span.addEvent(`retry ${url}`);
  span.end();
  await shutdown();

  expect(receiver.text()).not.toContain(token);
  expect(receiver.text()).not.toMatch(/example\.com|token=|\?next/);
  expect(receiver.spans()[0]).toMatchObject({
    name: 'fetch GET http://gateway:8080/auth/recovery/{rescue_token}',
    attributes: { 'http.route': '/settings/password' },
    status: 2,
  });
  await receiver.close();
});

it('records nothing for requests the service asks to leave out, nor their children', async () => {
  const receiver = await startReceiver();
  vi.stubEnv('OTEL_EXPORTER_OTLP_ENDPOINT', receiver.url);
  const shutdown = start('test-service', {
    ignore: (attributes) => attributes['http.target'] === '/healthz',
  });
  const tracer = trace.getTracer('test');
  tracer.startActiveSpan('GET', { attributes: { 'http.target': '/healthz' } }, (span) => {
    tracer.startSpan('render').end();
    span.end();
  });
  tracer.startSpan('GET /kept').end();
  await shutdown();
  expect(receiver.spans().map((s) => s.name)).toEqual(['GET /kept']);
  await receiver.close();
});

it('takes addresses and tokens out of the exported copy of a log record', async () => {
  const receiver = await startReceiver();
  vi.stubEnv('OTEL_EXPORTER_OTLP_ENDPOINT', receiver.url);
  const shutdown = start('test-service');
  const written: string[] = [];
  const line = `${JSON.stringify({
    level: 50,
    err: { message: `no ada@example.com at /auth/recovery/${token}` },
    msg: `failed: token=${token}`,
  })}\n`;
  logDestination({ write: (text) => written.push(text) }).write(line);
  await shutdown();

  expect(written).toEqual([line]);
  expect(receiver.logs()).toHaveLength(1);
  expect(receiver.text()).not.toContain(token);
  expect(receiver.text()).not.toContain('example.com');
  await receiver.close();
});
