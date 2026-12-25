import { connectMessaging } from '@ds/messaging';
import { pino } from 'pino';
import { createApp } from './app.ts';
import { consumeCommands } from './commands.ts';
import { readConfig } from './config.ts';
import { closePool, createPool, ping } from './database/pool.ts';
import { smtpEmulator } from './notifications/infrastructure/smtp-emulator.ts';
import { registerNotifications } from './notifications/module.ts';

const config = readConfig(process.env);
const logger = pino({ base: { service: 'notification-service' } });
const pool = createPool(config.databaseUrl);
const messaging = connectMessaging({ url: config.amqpUrl, logger });
const mailer = smtpEmulator();
consumeCommands({ pool, messaging, logger, mailer, webUrl: config.webUrl });
const events = registerNotifications({
  pool,
  brokers: config.kafkaBrokers,
  webUrl: config.webUrl,
  logger,
  mailer,
});

const server = createApp(() => ping(pool)).listen(config.port, (error) => {
  if (error) throw error;
  logger.info({ port: config.port }, 'service started');
});

async function shutDown() {
  server.close();
  // Running handlers still need the database, so it closes last.
  await Promise.all([messaging.close(), events.close()]);
  await closePool(pool);
}

for (const signal of ['SIGTERM', 'SIGINT']) process.once(signal, shutDown);
