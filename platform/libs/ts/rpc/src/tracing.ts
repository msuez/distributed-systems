// A client span and a duration for every attempt, with its context sent to the server.
import { Code, ConnectError, type Interceptor } from '@connectrpc/connect';
import { instruments, SECONDS } from '@ds/telemetry/instruments';
import { context, propagation, SpanKind, SpanStatusCode, trace } from '@opentelemetry/api';

const duration = instruments('@ds/rpc', (meter) =>
  meter.createHistogram('rpc.client.call.duration', SECONDS),
);

/** As gRPC writes them: `NotFound` is `NOT_FOUND`. */
const statusName = (error: unknown) =>
  Code[ConnectError.from(error).code].replace(/([a-z])([A-Z])/g, '$1_$2').toUpperCase();

export const tracing: Interceptor = (next) => (request) => {
  const method = `${request.service.typeName}/${request.method.name}`;
  const attributes = { 'rpc.system.name': 'grpc', 'rpc.method': method };
  const options = { kind: SpanKind.CLIENT, attributes };
  return trace.getTracer('@ds/rpc').startActiveSpan(method, options, async (span) => {
    propagation.inject(context.active(), request.header, {
      set: (header, name, value) => header.set(name, value),
    });
    const started = performance.now();
    let status = 'OK';
    try {
      return await next(request);
    } catch (error) {
      // The code alone: a message can carry what the caller sent.
      status = statusName(error);
      span.setAttribute('error.type', status);
      span.setStatus({ code: SpanStatusCode.ERROR });
      throw error;
    } finally {
      span.setAttribute('rpc.response.status_code', status);
      span.end();
      const seconds = (performance.now() - started) / 1000;
      duration().record(seconds, { ...attributes, 'rpc.response.status_code': status });
    }
  });
};
