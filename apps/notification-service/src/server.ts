import { connectMessaging } from '@ds/messaging';
import { pino } from 'pino';
import { createApp } from './app.ts';
import { readConfig } from './config.ts';
import { registerContacts } from './contacts/module.ts';
import { closePool, createPool, ping } from './database/pool.ts';

const config = readConfig(process.env);
const logger = pino({ base: { service: 'notification-service' } });
const pool = createPool(config.databaseUrl);
const messaging = connectMessaging({ url: config.amqpUrl, logger });
registerContacts({ pool, messaging, logger });

const server = createApp(() => ping(pool)).listen(config.port, (error) => {
  if (error) throw error;
  logger.info({ port: config.port }, 'service started');
});

async function shutDown() {
  server.close();
  // Running handlers still need the database, so it closes last.
  await messaging.close();
  await closePool(pool);
}

for (const signal of ['SIGTERM', 'SIGINT']) process.once(signal, shutDown);
