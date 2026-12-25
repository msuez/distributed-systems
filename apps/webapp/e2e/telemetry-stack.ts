// The built web app and the real gateway, both exporting to a receiver of their own.
import { spawn } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { startReceiver } from '@ds/telemetry/testing/receiver.ts';
import { freePort, startApp, waitUntilHealthy } from './app-server.ts';

const gatewayScript = fileURLToPath(
  new URL('../../api-gateway/src/testing/traced-gateway.ts', import.meta.url),
);

export async function startTelemetryStack() {
  const receiver = await startReceiver();
  // Exports often, so that a test does not wait for the usual batches.
  const env = {
    ...receiver.env,
    OTEL_BSP_SCHEDULE_DELAY: '200',
    OTEL_BLRP_SCHEDULE_DELAY: '200',
    OTEL_METRIC_EXPORT_INTERVAL: '500',
  };
  const port = await freePort();
  const gateway = spawn('node', [gatewayScript], {
    env: { ...process.env, ...env, PORT: String(port) },
    stdio: 'ignore',
  });
  const gatewayUrl = `http://localhost:${port}`;
  await waitUntilHealthy(gatewayUrl);
  const app = await startApp(gatewayUrl, env);
  return {
    receiver,
    url: app.url,
    async stop() {
      app.stop();
      gateway.kill('SIGKILL');
      await receiver.close();
    },
  };
}
