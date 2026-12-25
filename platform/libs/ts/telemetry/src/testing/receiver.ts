// A stand-in for the Collector and the logger sidecar: keeps every OTLP/HTTP request it gets.
import { createServer } from 'node:http';
import type { AddressInfo } from 'node:net';
import { decodeLogs, decodeMetrics, decodeSpans } from './otlp.ts';

export async function startReceiver() {
  const requests: { path: string; body: Buffer }[] = [];
  const server = createServer(async (request, response) => {
    const chunks: Buffer[] = [];
    for await (const chunk of request) chunks.push(chunk);
    requests.push({ path: request.url ?? '', body: Buffer.concat(chunks) });
    response.writeHead(200, { 'Content-Type': 'application/x-protobuf' }).end();
  });
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  const url = `http://127.0.0.1:${(server.address() as AddressInfo).port}`;
  const bodies = (path: string) => requests.filter((r) => r.path === path).map((r) => r.body);
  return {
    url,
    /** The environment that makes a service export here. */
    env: {
      OTEL_EXPORTER_OTLP_ENDPOINT: url,
      OTEL_EXPORTER_OTLP_LOGS_ENDPOINT: `${url}/v1/logs`,
    },
    bodies,
    /** Every exported byte as text: strings travel as UTF-8, so a leak shows here. */
    text: () => requests.map((r) => r.body.toString('utf8')).join('\n'),
    spans: () => bodies('/v1/traces').flatMap(decodeSpans),
    logs: () => bodies('/v1/logs').flatMap(decodeLogs),
    /** The latest of each series: exports are cumulative, and several services may send here. */
    metrics: () => {
      const series = bodies('/v1/metrics')
        .flatMap(decodeMetrics)
        .map((point) => {
          const { resource, name, attributes } = point;
          return [JSON.stringify([resource['service.name'], name, attributes]), point] as const;
        });
      return [...new Map(series).values()];
    },
    close: () => new Promise((resolve) => server.close(resolve)),
  };
}
