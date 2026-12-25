import { Code, ConnectError, createRouterTransport } from '@connectrpc/connect';
import { AuthService } from '@ds/contracts/auth/v1/auth_service_pb.js';
import { createRpc } from '@ds/rpc';
import { pino } from 'pino';
import request from 'supertest';
import { expect, it } from 'vitest';
import { createApp } from '../app.ts';

it('logs the full contract route when a handler fails', async () => {
  const lines: string[] = [];
  const logger = pino({ level: 'info' }, { write: (line) => lines.push(line) });
  const auth = createRouterTransport(({ service }) => {
    service(AuthService, {
      signup: () => {
        throw new ConnectError('taken', Code.AlreadyExists);
      },
    });
  });
  await request(createApp({ rpc: createRpc({ auth }), logger }))
    .post('/auth/signup')
    .send({ name: 'Ada', email: 'ada@example.com', password: 'correct horse' });
  expect(JSON.parse(lines.at(-1) ?? '{}')).toMatchObject({ route: '/auth/signup', status: 409 });
  expect(lines.join()).not.toMatch(/ada@example|correct horse/);
});
