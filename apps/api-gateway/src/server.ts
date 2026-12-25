import { createRpc, grpcTransport } from '@ds/rpc';
import { logDestination, start } from '@ds/telemetry';
import { pino } from 'pino';
import { createApp } from './app.ts';
import { remoteKeys } from './auth/remote-keys.ts';

const {
  PORT = '8080',
  AUTH_SERVICE_URL = 'http://localhost:50051',
  AUTH_JWKS_URL = 'http://localhost:8081/.well-known/jwks.json',
} = process.env;

// Before anything that reports: instruments made earlier would stay silent.
const flushTelemetry = start('api-gateway');
const logger = pino({ base: { service: 'api-gateway' } }, logDestination(pino.destination(1)));
const rpc = createRpc({ auth: grpcTransport(AUTH_SERVICE_URL) });
const server = createApp({ rpc, logger, jwks: remoteKeys(new URL(AUTH_JWKS_URL)) }).listen(
  Number(PORT),
  (error) => {
    if (error) throw error;
    logger.info({ port: PORT }, 'service started');
  },
);

// Telemetry goes last, so that it can report the requests that were still running.
const shutDown = () =>
  server.close(async () => {
    await flushTelemetry();
    // A connection to a collector that does not answer would keep the process alive for a minute.
    process.exit();
  });
process.once('SIGTERM', shutDown);
process.once('SIGINT', shutDown);
