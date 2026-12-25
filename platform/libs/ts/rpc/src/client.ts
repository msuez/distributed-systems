import { MethodOptions_IdempotencyLevel as Level } from '@bufbuild/protobuf/wkt';
import {
  type CallOptions,
  Code,
  ConnectError,
  createClient,
  type Transport,
} from '@connectrpc/connect';
import { context, propagation } from '@opentelemetry/api';
import { toRpcError } from './errors.ts';
import {
  type MethodKey,
  methods,
  type RequestBody,
  type ResponseBody,
  type Target,
  targetOf,
} from './methods.ts';
import { createPolicy, limits } from './policy.ts';

export interface RpcOptions {
  /** Required by methods that change state. Reuse it only to repeat the same request. */
  idempotencyKey?: string;
}

type Call = (body: unknown, options: CallOptions) => Promise<unknown>;

export function createRpc(transports: Record<Target, Transport>) {
  const targets = Object.keys(transports) as Target[];
  const policies = Object.fromEntries(targets.map((target) => [target, createPolicy()])) as Record<
    Target,
    ReturnType<typeof createPolicy>
  >;

  async function rpcRequest<K extends MethodKey>(
    key: K,
    body: RequestBody<K>,
    { idempotencyKey }: RpcOptions = {},
  ): Promise<ResponseBody<K>> {
    const method = methods[key];
    const target = targetOf(key);
    const level: Level = method.idempotency;
    if (level === Level.IDEMPOTENT && !idempotencyKey) {
      throw new ConnectError(`${key} needs an idempotency key`, Code.InvalidArgument);
    }

    const headers = new Headers(idempotencyKey ? { 'idempotency-key': idempotencyKey } : {});
    propagation.inject(context.active(), headers, { set: (h, name, value) => h.set(name, value) });

    const client: unknown = createClient(method.parent, transports[target]);
    const call = (client as Record<string, Call>)[method.localName] as Call;
    const deadline = Date.now() + limits.callMs;

    const attempt = () => {
      const timeoutMs = Math.min(limits.attemptMs, deadline - Date.now());
      if (timeoutMs <= 0) throw new ConnectError(`${key} deadline`, Code.DeadlineExceeded);
      return call(body, { headers, timeoutMs });
    };
    try {
      return (await policies[target](
        level !== Level.IDEMPOTENCY_UNKNOWN,
        attempt,
      )) as ResponseBody<K>;
    } catch (error) {
      throw toRpcError(error, target);
    }
  }
  return { rpcRequest };
}
