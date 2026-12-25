import { describe, expect, it } from 'vitest';
import { readConfig } from './config.ts';

const env = { AMQP_URL: 'amqp://broker', NOTIFICATION_DATABASE_URL: 'mysql://db/notification' };

describe('readConfig', () => {
  it('reads the required URLs and defaults the port to 8080', () => {
    expect(readConfig(env)).toEqual({
      amqpUrl: env.AMQP_URL,
      databaseUrl: env.NOTIFICATION_DATABASE_URL,
      port: 8080,
    });
    expect(readConfig({ ...env, PORT: '9000' }).port).toBe(9000);
  });

  it.each(['AMQP_URL', 'NOTIFICATION_DATABASE_URL'])('refuses to start without %s', (name) => {
    expect(() => readConfig({ ...env, [name]: '' })).toThrow(name);
  });
});
