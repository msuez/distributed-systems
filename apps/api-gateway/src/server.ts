import { createRpc, grpcTransport } from '@ds/rpc';
import { pino } from 'pino';
import { createApp } from './app.ts';
import { remoteKeys } from './auth/remote-keys.ts';

const {
  PORT = '8080',
  AUTH_SERVICE_URL = 'http://localhost:50051',
  AUTH_JWKS_URL = 'http://localhost:8081/.well-known/jwks.json',
} = process.env;

const logger = pino({ base: { service: 'api-gateway' } });
const rpc = createRpc({ auth: grpcTransport(AUTH_SERVICE_URL) });
const server = createApp({ rpc, logger, jwks: remoteKeys(new URL(AUTH_JWKS_URL)) }).listen(
  Number(PORT),
  (error) => {
    if (error) throw error;
    logger.info({ port: PORT }, 'service started');
  },
);

process.once('SIGTERM', () => server.close());
process.once('SIGINT', () => server.close());
