import { describe, expect, it } from 'vitest';
import { readConfig } from './config.ts';

const env = {
  AMQP_URL: 'amqp://broker',
  NOTIFICATION_DATABASE_URL: 'mysql://db/notification',
  KAFKA_BROKERS: 'kafka-a:9092,kafka-b:9092',
  WEB_URL: 'http://web',
};

describe('readConfig', () => {
  it('reads the required URLs and defaults the port to 8080', () => {
    expect(readConfig(env)).toEqual({
      amqpUrl: env.AMQP_URL,
      databaseUrl: env.NOTIFICATION_DATABASE_URL,
      kafkaBrokers: ['kafka-a:9092', 'kafka-b:9092'],
      webUrl: env.WEB_URL,
      port: 8080,
    });
    expect(readConfig({ ...env, PORT: '9000' }).port).toBe(9000);
  });

  it.each(Object.keys(env))('refuses to start without %s', (name) => {
    expect(() => readConfig({ ...env, [name]: '' })).toThrow(name);
  });

  it('refuses a WEB_URL that is not a URL, which no link could be built from', () => {
    expect(() => readConfig({ ...env, WEB_URL: 'app.localhost' })).toThrow('WEB_URL');
  });
});
