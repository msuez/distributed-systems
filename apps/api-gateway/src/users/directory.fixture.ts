import { type Code, ConnectError, createRouterTransport } from '@connectrpc/connect';
import { AuthService, UserStatus } from '@ds/contracts/auth/v1/auth_service_pb.js';
import { createRpc } from '@ds/rpc';
import { pino } from 'pino';
import { createApp } from '../app.ts';

export const id = '0192f0c1-2b3a-7c4d-8e5f-6a7b8c9d0e1f';
const createdAt = { seconds: 1_800_000_000n, nanos: 5_000_000 };
export const ada = { userId: id, status: UserStatus.ACTIVE, name: 'Ada', createdAt };

interface Answers {
  error?: Code;
  nextPageToken?: string;
  user?: { userId: string; status: UserStatus };
}

/** The app in front of a fake auth-service that records what it was asked. */
export function setup({ error, nextPageToken = '', user = ada }: Answers = {}) {
  const calls: object[] = [];
  const answer = <T>(call: object, response: T) => {
    calls.push(call);
    if (error) throw new ConnectError('detail from the service', error);
    return response;
  };
  const auth = createRouterTransport(({ service }) => {
    service(AuthService, {
      listUsers: ({ pageSize, pageToken }) =>
        answer({ pageSize, pageToken }, { users: [ada], nextPageToken }),
      getUser: ({ userId }) => answer({ userId }, { user }),
    });
  });
  const app = createApp({ rpc: createRpc({ auth }), logger: pino({ level: 'silent' }) });
  return { app, calls };
}
