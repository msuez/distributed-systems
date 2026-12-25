import { createServer, type Http2Server } from 'node:http2';
import type { AddressInfo } from 'node:net';
import { Code, ConnectError } from '@connectrpc/connect';
import { connectNodeAdapter } from '@connectrpc/connect-node';
import { AuthService } from '@ds/contracts/auth/v1/auth_service_pb.js';
import { startSession } from '@ds/telemetry/testing/session.ts';
import { context, trace } from '@opentelemetry/api';
import { afterEach, beforeEach, expect, it } from 'vitest';
import { createRpc, grpcTransport } from './index.ts';

const headers: (string | string[] | undefined)[] = [];
let server: Http2Server;
let session: Awaited<ReturnType<typeof startSession>>;
let rpc: ReturnType<typeof createRpc>;

beforeEach(async () => {
  headers.length = 0;
  server = createServer(
    connectNodeAdapter({
      routes: ({ service }) => {
        service(AuthService, {
          getUser: ({ userId }, { requestHeader }) => {
            headers.push(requestHeader.get('traceparent') ?? undefined);
            if (userId === 'missing') throw new ConnectError('no ada@example.com', Code.NotFound);
            return {};
          },
          signin: () => {
            throw new ConnectError('down', Code.Unavailable);
          },
        });
      },
    }),
  );
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  session = await startSession();
  const { port } = server.address() as AddressInfo;
  rpc = createRpc({ auth: grpcTransport(`http://127.0.0.1:${port}`) });
});
afterEach(async () => {
  await session.close();
  server.close();
});

it('traces a call as a client span and sends its context along', async () => {
  const parent = trace.getTracer('test').startSpan('request');
  await context.with(trace.setSpan(context.active(), parent), () =>
    rpc.rpcRequest('auth:get-user', { userId: 'u1' }),
  );
  parent.end();
  await session.flush();

  const span = session.spans().find((s) => s.kind === 3);
  expect(span).toMatchObject({
    name: 'auth.v1.AuthService/GetUser',
    traceId: parent.spanContext().traceId,
    parentSpanId: parent.spanContext().spanId,
    attributes: { 'rpc.method': 'auth.v1.AuthService/GetUser', 'rpc.response.status_code': 'OK' },
  });
  expect(headers).toEqual([`00-${span?.traceId}-${span?.spanId}-01`]);
  expect(session.metrics()).toContainEqual(
    expect.objectContaining({ name: 'rpc.client.call.duration', unit: 's', value: 1 }),
  );
});

it('marks a failed call with its code and never its message', async () => {
  await expect(rpc.rpcRequest('auth:get-user', { userId: 'missing' })).rejects.toThrow();
  await session.flush();
  expect(session.spans()).toEqual([
    expect.objectContaining({
      status: 2,
      attributes: expect.objectContaining({ 'rpc.response.status_code': 'NOT_FOUND' }),
    }),
  ]);
  expect(session.text()).not.toContain('example.com');
});

it('reports the state of each circuit', async () => {
  const call = () => rpc.rpcRequest('auth:signin', { email: 'a@b.co', password: 'x' });
  await Promise.allSettled(Array.from({ length: 25 }, call));
  await session.flush();
  const states = session.metrics().filter((point) => point.name === 'ds.circuit.state');
  const of = (target: string) => states.find((p) => p.attributes.target === target)?.value;
  expect(of('auth:signin')).toBe(2);
  expect(of('auth:get-user')).toBe(0);
});
