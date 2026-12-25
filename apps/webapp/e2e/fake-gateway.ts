// In-memory stand-in for api-gateway, limited to what the published contract defines.
import { randomUUID } from 'node:crypto';
import { createServer, type IncomingMessage, type ServerResponse } from 'node:http';
import type { AddressInfo } from 'node:net';
import { handle } from './fake-routes.ts';
import { createState } from './fake-state.ts';

const readBody = async (request: IncomingMessage) => {
  let text = '';
  for await (const chunk of request) text += chunk;
  return text ? JSON.parse(text) : {};
};

const send = (response: ServerResponse, status: number, body: unknown) => {
  const type = status < 400 ? 'application/json' : 'application/problem+json';
  response.writeHead(status, {
    'Content-Type': type,
    ...(status === 429 && { 'Retry-After': '30' }),
  });
  response.end(body && JSON.stringify(body));
};

export const startFakeGateway = async () => {
  const state = createState();
  const server = createServer(async (request, response) => {
    const body = await readBody(request);
    const path = request.url ?? '';
    state.requests.push({ path, headers: request.headers, body });
    const code = state.failures.shift() ?? (state.down ? 'service_unavailable' : undefined);
    const [status, payload] = code
      ? state.problem(code)
      : handle(state, { path, headers: request.headers, body }, randomUUID);
    setTimeout(() => send(response, status, payload), state.delayMs);
  });
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  const { port } = server.address() as AddressInfo;
  return {
    state,
    url: `http://127.0.0.1:${port}`,
    close: () => new Promise((resolve) => server.close(resolve)),
  };
};
