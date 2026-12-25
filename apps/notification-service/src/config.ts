export function readConfig(env: Record<string, string | undefined>) {
  const required = (name: string) => {
    const value = env[name];
    if (!value) throw new Error(`${name} is required`);
    return value;
  };
  return {
    amqpUrl: required('AMQP_URL'),
    databaseUrl: required('NOTIFICATION_DATABASE_URL'),
    port: Number(env.PORT || 8080),
  };
}
