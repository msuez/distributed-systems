import { Code, ConnectError, createRouterTransport } from '@connectrpc/connect';
import { AuthService } from '@ds/contracts/auth/v1/auth_service_pb.js';
import { describe, expect, it } from 'vitest';
import { createRpc } from './index.ts';
import { limits } from './policy.ts';

const credentials = { email: 'ada@example.com', password: 'correct horse' };
const session = { userId: 'u1', sessionVersion: 1 };

function setup(signin: () => Promise<{ accessToken: string }>) {
  const transport = createRouterTransport(({ service }) => {
    service(AuthService, { signin, getProfile: () => ({ userId: 'u1' }) });
  });
  return createRpc({ auth: transport });
}

describe('methods of one service', () => {
  it('do not share the in-flight limit', async () => {
    let release = () => {};
    const gate = new Promise<void>((resolve) => {
      release = resolve;
    });
    const { rpcRequest } = setup(() => gate.then(() => ({ accessToken: 't' })));
    const busy = Array.from({ length: limits.maxInFlight }, () =>
      rpcRequest('auth:signin', credentials),
    );
    const profile = rpcRequest('auth:get-profile', session);
    await expect(profile).resolves.toMatchObject({ userId: 'u1' });
    release();
    await Promise.all(busy);
  });

  it('do not share the circuit', async () => {
    const { rpcRequest } = setup(() => Promise.reject(new ConnectError('', Code.Unavailable)));
    const failures = Array.from({ length: limits.breaker.minCalls }, () =>
      rpcRequest('auth:signin', credentials),
    );
    await Promise.allSettled(failures);
    await expect(rpcRequest('auth:signin', credentials)).rejects.toThrow('circuit is open');
    await expect(rpcRequest('auth:get-profile', session)).resolves.toMatchObject({ userId: 'u1' });
  });
});
