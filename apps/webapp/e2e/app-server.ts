// One `next start` per worker, pointed at that worker's fake gateway.
import { spawn } from 'node:child_process';
import { type AddressInfo, createServer } from 'node:net';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('..', import.meta.url));

export const freePort = () =>
  new Promise<number>((resolve) => {
    const probe = createServer().listen(0, () => {
      const { port } = probe.address() as AddressInfo;
      probe.close(() => resolve(port));
    });
  });

export const waitUntilHealthy = async (url: string) => {
  for (let attempt = 0; attempt < 150; attempt++) {
    const response = await fetch(`${url}/healthz`).catch(() => undefined);
    if (response?.ok) return;
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  throw new Error(`the app did not become healthy at ${url}`);
};

export const startApp = async (apiUrl: string, env: Record<string, string> = {}) => {
  const port = await freePort();
  const child = spawn('node_modules/.bin/next', ['start'], {
    cwd: root,
    env: { ...process.env, PORT: String(port), API_URL: apiUrl, COOKIE_SECURE: 'false', ...env },
    stdio: 'ignore',
  });
  const url = `http://localhost:${port}`;
  await waitUntilHealthy(url);
  return { url, stop: () => child.kill() };
};
