export function readConfig(env: Record<string, string | undefined>) {
  const required = (name: string) => {
    const value = env[name];
    if (!value) throw new Error(`${name} is required`);
    return value;
  };
  const webUrl = required('WEB_URL');
  if (!URL.canParse(webUrl)) throw new Error('WEB_URL is not a URL');
  return {
    amqpUrl: required('AMQP_URL'),
    databaseUrl: required('NOTIFICATION_DATABASE_URL'),
    kafkaBrokers: required('KAFKA_BROKERS').split(','),
    webUrl,
    port: Number(env.PORT || 8080),
  };
}
