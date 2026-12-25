import { createGrpcTransport } from '@connectrpc/connect-node';
import { tracing } from './tracing.ts';

/** Plain-text HTTP/2: the service mesh adds mutual TLS between pods. */
export const grpcTransport = (baseUrl: string) =>
  createGrpcTransport({ baseUrl, interceptors: [tracing] });
