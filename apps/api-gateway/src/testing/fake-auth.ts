// auth-service's gRPC API and key set, in memory, for tests that need a whole gateway.
import { createServer as createHttpServer } from 'node:http';
import { createServer } from 'node:http2';
import type { AddressInfo } from 'node:net';
import { Code, ConnectError } from '@connectrpc/connect';
import { connectNodeAdapter } from '@connectrpc/connect-node';
import { AuthService } from '@ds/contracts/auth/v1/auth_service_pb.js';
import { signingKey, userId } from '../auth/tokens.fixture.ts';

export const person = {
  name: 'Grace Brewster Hopper',
  email: 'grace.hopper@example.com',
  password: 'nanoseconds-in-a-wire',
};
/** A token that works, one auth-service does not know, and one it answers 400 for. */
export const tokens = {
  good: 'Gd0_-'.padEnd(43, 'q'),
  unknown: 'Un0_-'.padEnd(43, 'w'),
  refused: 'Rf0_-'.padEnd(43, 'z'),
};

const listening = async (server: ReturnType<typeof createServer | typeof createHttpServer>) => {
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  return `http://127.0.0.1:${(server.address() as AddressInfo).port}`;
};

export async function startFakeAuth() {
  const key = await signingKey();
  const grpc = createServer(
    connectNodeAdapter({
      routes: ({ service }) => {
        service(AuthService, {
          signup: () => ({ userId, status: 1 }),
          getUser: () => ({ user: { userId, status: 1 } }),
          signin: async ({ password }) => {
            if (password !== person.password) {
              throw new ConnectError(`no ${person.email}`, Code.Unauthenticated);
            }
            const expiresAt = { seconds: BigInt(Math.floor(Date.now() / 1000) + 3600) };
            return { accessToken: await key.sign(), expiresAt };
          },
          getProfile: () => ({ userId, ...person, status: 2, createdAt: { seconds: 1n } }),
          requestRecovery: () => ({}),
          resetPassword: ({ rescueToken }) => {
            if (rescueToken === tokens.unknown) {
              throw new ConnectError(`no token of ${person.email}`, Code.NotFound);
            }
            if (rescueToken === tokens.refused) {
              throw new ConnectError('password refused', Code.InvalidArgument);
            }
            return {};
          },
        });
      },
    }),
  );
  const keys = createHttpServer((_request, response) => {
    response.setHeader('Content-Type', 'application/json');
    response.end(JSON.stringify({ keys: [key.jwk] }));
  });
  return {
    url: await listening(grpc),
    jwksUrl: `${await listening(keys)}/.well-known/jwks.json`,
    close: () => {
      grpc.close();
      keys.close();
    },
  };
}
