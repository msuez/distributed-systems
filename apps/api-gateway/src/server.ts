import { createRpc, grpcTransport } from '@ds/rpc';
import { pino } from 'pino';
import { createApp } from './app.ts';

const { PORT = '8080', AUTH_SERVICE_URL = 'http://localhost:50051' } = process.env;

const logger = pino({ base: { service: 'api-gateway' } });
const rpc = createRpc({ auth: grpcTransport(AUTH_SERVICE_URL) });
const server = createApp({ rpc, logger }).listen(Number(PORT), (error) => {
  if (error) throw error;
  logger.info({ port: PORT }, 'service started');
});

process.once('SIGTERM', () => server.close());
process.once('SIGINT', () => server.close());
